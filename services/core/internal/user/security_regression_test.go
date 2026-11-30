package user

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"mybilibili/pkg/auth"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gin-gonic/gin"
)

// securityTestHandler 构造带 mock DB 的 handler，绕过外部依赖。
func securityTestHandler(t *testing.T) (*UserExtendHandler, sqlmock.Sqlmock) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return &UserExtendHandler{svc: &Service{repo: &Repository{db: db}, jwt: auth.NewJWT("test")}}, mock
}

func securityRequest(h *UserExtendHandler, method, path, body string, headers map[string]string) *httptest.ResponseRecorder {
	mux := http.NewServeMux()
	h.Register(mux)
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	return w
}

// 攻击回归 1：忘记密码缺少/错误验证码必须被拒绝，不能有 UPDATE users 触达。
func TestSecurity_ForgotPassword_RequiresValidCode(t *testing.T) {
	for _, tc := range []struct {
		name, body string
	}{
		{"missing code", `{"email":"victim@example.com","newPassword":"hacked"}`},
		{"wrong code", `{"email":"victim@example.com","code":"000000","newPassword":"hacked"}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h, mock := securityTestHandler(t)
			if tc.name == "wrong code" {
				mock.ExpectQuery(`SELECT id FROM verification_codes`).
					WillReturnError(sql.ErrNoRows) // 验证码不存在/已用/过期
			}
			w := securityRequest(h, http.MethodPost, "/api/v1/user/password/forgot", tc.body, nil)
			if w.Code != http.StatusBadRequest {
				t.Fatalf("应拒绝账号接管, got %d body=%s", w.Code, w.Body.String())
			}
			// 没有任何 UPDATE users password 的期望 → 若代码试图执行会 panic/fail
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatalf("意外触达数据库: %v", err)
			}
		})
	}
}

// 攻击回归 2：settings 更新时注入列名必须被忽略，不能拼进 SQL。
func TestSecurity_SettingsUpdate_RejectsInjectedColumn(t *testing.T) {
	h, mock := securityTestHandler(t)
	// 只期望 INSERT；任何带注入列名的 UPDATE 都不会被 mock 接受。
	mock.ExpectExec(`INSERT INTO message_settings`).WillReturnResult(sqlmock.NewResult(0, 1))
	payload := `{"user_id = 0 --":"1","x'); DROP TABLE users;--":"1"}`
	w := securityRequest(h, http.MethodPut, "/api/v1/user/settings/message", payload,
		map[string]string{"X-User-Id": "7"})
	if w.Code != http.StatusOK {
		t.Fatalf("合法字段应成功, got %d body=%s", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("注入列名被执行: %v", err)
	}
}

// 攻击回归 3：bcrypt 哈希不应等于明文 sha256（验证不再用可离线爆破的无盐哈希）。
func TestSecurity_PasswordUsesBcrypt(t *testing.T) {
	hash, err := HashPassword("correct horse battery staple")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(hash, "$2") {
		t.Fatalf("必须使用 bcrypt, got %q", hash)
	}
	ok, needUpgrade := VerifyPassword(hash, "correct horse battery staple")
	if !ok || needUpgrade {
		t.Fatalf("bcrypt 校验失败 ok=%v upgrade=%v", ok, needUpgrade)
	}
	ok, _ = VerifyPassword(hash, "wrong")
	if ok {
		t.Fatal("错误密码不应通过")
	}
}

// 攻击回归 4：生产默认必须强制图形验证码，无验证码直接调登录接口要被拒绝。
func TestSecurity_LoginRequiresCaptchaInProduction(t *testing.T) {
	t.Setenv("CAPTCHA_DISABLED", "false") // 模拟生产（未显式关闭）
	if !captchaRequired() {
		t.Fatal("生产环境默认应强制验证码")
	}
	h, mock := securityTestHandler(t)
	// 无 captchaId → 直接拒绝，不应触达任何登录/DB 写
	w := securityRequest(h, http.MethodPost, "/api/v1/user/login",
		`{"username":"victim","password":"pwd"}`, nil)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("无验证码登录应被拒, got %d body=%s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "captcha") {
		t.Fatalf("应提示验证码错误, body=%s", w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("拒绝路径不应触达数据库: %v", err)
	}
}
