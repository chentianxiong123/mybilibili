package auth

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInspectWAF_AttackPayloads(t *testing.T) {
	cases := []struct {
		name, target, ua, body, contentType, wantRule string
		extraHeader                                   string
	}{
		{name: "sqli or", target: "/api/v1/search/videos?q=%27%20OR%201%3D1", wantRule: "sqli"},
		{name: "sqli union select", target: "/api/v1/search/videos?q=UNION%20SELECT%20password", wantRule: "sqli"},
		{name: "sqli comment", target: "/api/v1/search/videos?q=--%20comment", wantRule: "sqli"},
		{name: "sqli sleep", target: "/api/v1/user/login?u=sleep(5)", wantRule: "sqli"},
		{name: "xss script", target: "/api/v1/search/videos?q=%3Cscript%3Ealert(1)%3C%2Fscript%3E", wantRule: "xss"},
		{name: "xss javascript", target: "/api/v1/search/videos?q=javascript%3Aalert(1)", wantRule: "xss"},
		{name: "xss onerror", target: "/api/v1/search/videos?q=%3Cimg%20onerror%3Dalert(1)%3E", wantRule: "xss"},
		{name: "sqli json body", target: "/api/v1/user/login", body: `{"username":"' OR 1=1","password":"x"}`, contentType: "application/json", wantRule: "sqli"},
		{name: "xss json body", target: "/api/v1/admin/login", body: `{"name":"<script>alert(1)</script>"}`, contentType: "application/json", wantRule: "xss"},
		{name: "traversal raw", target: "/api/v1/search/videos?q=../../etc/passwd", wantRule: "path-traversal"},
		{name: "traversal encoded", target: "/api/v1/search/videos?q=%2e%2e%2fetc%2fpasswd", wantRule: "path-traversal"},
		{name: "scanner ua", target: "/api/v1/search/videos", ua: "sqlmap/1.7", wantRule: "scanner-ua"},
		{name: "long url", target: "/api/v1/search/videos?q=" + strings.Repeat("a", 4200), wantRule: "long-url"},
		{name: "long header", target: "/api/v1/search/videos", extraHeader: strings.Repeat("b", 9000), wantRule: "long-header"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, tc.target, strings.NewReader(tc.body))
			if tc.contentType != "" {
				req.Header.Set("Content-Type", tc.contentType)
			}
			if tc.ua != "" {
				req.Header.Set("User-Agent", tc.ua)
			}
			if tc.extraHeader != "" {
				req.Header.Set("X-Payload", tc.extraHeader)
			}
			f := inspectWAF(req)
			require.NotNil(t, f, "攻击载荷必须命中")
			assert.Equal(t, tc.wantRule, f.Rule)
		})
	}
}

func TestInspectWAF_NoFalsePositives(t *testing.T) {
	cases := []struct {
		name, target, body, contentType string
	}{
		{name: "normal search words", target: "/api/v1/search/videos?q=how%20to%20select%20data%20from%20mysql"},
		{name: "normal math", target: "/api/v1/search/videos?q=1%2B1%3D2"},
		{name: "non-strict endpoint payload", target: "/api/v1/video/detail?id=%27%20OR%201%3D1"},
		{name: "comment endpoint xss", target: "/api/v1/comment/add?content=%3Cscript%3Ealert(1)%3C%2Fscript%3E"},
		{name: "comment endpoint sqli", target: "/api/v1/comment/add?content=%27%20OR%201%3D1"},
		{name: "manuscript comment wildcard", target: "/api/v1/manuscript/42/comment?content=%3Cscript%3Ealert(1)%3C%2Fscript%3E"},
		{name: "normal json body", target: "/api/v1/user/login", body: `{"username":"alice","password":"secret"}`, contentType: "application/json"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, tc.target, strings.NewReader(tc.body))
			if tc.contentType != "" {
				req.Header.Set("Content-Type", tc.contentType)
			}
			assert.Nil(t, inspectWAF(req))
		})
	}
}

func TestInspectWAF_BodyRestored(t *testing.T) {
	payload := `{"username":"alice","password":"secret"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/user/login", strings.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	assert.Nil(t, inspectWAF(req))
	got, err := io.ReadAll(req.Body)
	require.NoError(t, err)
	assert.Equal(t, payload, string(got), "WAF 检查后 body 必须原样交给下游")
}

func TestInspectWAF_BodyPayloadStillRestorable(t *testing.T) {
	payload := `{"username":"' OR 1=1"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/user/login", strings.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	f := inspectWAF(req)
	require.NotNil(t, f)
	assert.Equal(t, "sqli", f.Rule)
	got, err := io.ReadAll(req.Body)
	require.NoError(t, err)
	assert.Equal(t, payload, string(got))
}

func TestInspectWAF_ConfiguredBypassPrefix(t *testing.T) {
	t.Setenv("WAF_BYPASS_PREFIXES", "/api/v1/custom/content")
	req := httptest.NewRequest(http.MethodGet, "/api/v1/custom/content?q=%3Cscript%3Ealert(1)%3C%2Fscript%3E", nil)
	assert.Nil(t, inspectWAF(req))
}

func wafMiddleware() http.Handler {
	return IdentityMiddleware(NewJWT(mwSecret))(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
}

func wafRequest() *http.Request {
	req := httptest.NewRequest(http.MethodGet, "/api/v1/search/videos?q=%27%20OR%201%3D1", nil)
	req.RemoteAddr = "203.0.113.55:1234"
	return req
}

func TestWAFMiddleware_BlockMode(t *testing.T) {
	t.Setenv("WAF_ENABLED", "true")
	t.Setenv("WAF_MODE", "block")
	withIPReputationStore(t, NewMemIPReputationStore())
	withIPBlockStore(t, NewMemIPBlockStore())

	var called bool
	h := IdentityMiddleware(NewJWT(mwSecret))(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
	}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, wafRequest())

	assert.Equal(t, http.StatusForbidden, rec.Code)
	assert.JSONEq(t, `{"code":403,"message":"request rejected by WAF","data":null}`, rec.Body.String())
	assert.False(t, called, "block 模式必须拒绝请求")
	score, err := CurrentIPReputationStore().Score(context.Background(), "203.0.113.55")
	require.NoError(t, err)
	assert.Equal(t, 80, score, "命中必须扣分")
}

func TestWAFMiddleware_BlockEscalatesToIPBlock(t *testing.T) {
	t.Setenv("WAF_ENABLED", "true")
	t.Setenv("WAF_MODE", "block")
	withIPReputationStore(t, NewMemIPReputationStore())
	withIPBlockStore(t, NewMemIPBlockStore())
	h := wafMiddleware()

	// 3 次命中：100 → 80 → 60 → 40，第三次升级为 1 小时黑名单。
	for i := 0; i < 3; i++ {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, wafRequest())
		assert.Equal(t, http.StatusForbidden, rec.Code)
	}
	assert.True(t, IsIPBlocked(context.Background(), "203.0.113.55"))
	// 第 4 次请求先被 IP 黑名单拦下，响应与 WAF 区分。
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, wafRequest())
	assert.JSONEq(t, `{"code":403,"message":"ip address is blocked","data":null}`, rec.Body.String())
}

func TestWAFMiddleware_DetectModeDoesNotReject(t *testing.T) {
	t.Setenv("WAF_ENABLED", "true")
	t.Setenv("WAF_MODE", "detect")
	withIPReputationStore(t, NewMemIPReputationStore())
	withIPBlockStore(t, NewMemIPBlockStore())

	var called bool
	h := IdentityMiddleware(NewJWT(mwSecret))(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
	}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, wafRequest())

	assert.Equal(t, http.StatusOK, rec.Code, "detect 模式只记录不拒绝")
	assert.True(t, called)
	score, err := CurrentIPReputationStore().Score(context.Background(), "203.0.113.55")
	require.NoError(t, err)
	assert.Equal(t, IPReputationInitialScore, score, "detect 模式不应扣分，避免灰度期误封")
	assert.False(t, IsIPBlocked(context.Background(), "203.0.113.55"))
}

func TestWAFMiddleware_Disabled(t *testing.T) {
	t.Setenv("WAF_ENABLED", "false")
	t.Setenv("WAF_MODE", "block")
	withIPReputationStore(t, NewMemIPReputationStore())
	withIPBlockStore(t, NewMemIPBlockStore())

	var called bool
	h := IdentityMiddleware(NewJWT(mwSecret))(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
	}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, wafRequest())
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.True(t, called)
	score, err := CurrentIPReputationStore().Score(context.Background(), "203.0.113.55")
	require.NoError(t, err)
	assert.Equal(t, IPReputationInitialScore, score)
}

func TestWAFMiddleware_WhitelistBypass(t *testing.T) {
	t.Setenv("WAF_ENABLED", "true")
	t.Setenv("WAF_MODE", "block")
	withIPReputationStore(t, NewMemIPReputationStore())
	withIPBlockStore(t, NewMemIPBlockStore())

	var called bool
	h := IdentityMiddleware(NewJWT(mwSecret))(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
	}))
	req := httptest.NewRequest(http.MethodPost,
		"/api/v1/comment/add?content=%3Cscript%3Ealert(1)%3C%2Fscript%3E%20%27%20OR%201%3D1", nil)
	req.RemoteAddr = "203.0.113.55:1234"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusOK, rec.Code, "白名单内容端点必须跳过 WAF")
	assert.True(t, called)
}
