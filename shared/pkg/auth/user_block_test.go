package auth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestUserBlock_RevokesAllSessions(t *testing.T) {
	st := NewMemUserBlockStore()
	SetUserBlockStore(st)
	t.Cleanup(func() { SetUserBlockStore(nil) })

	ctx := context.Background()
	blockAt := time.Now()
	if err := st.Block(ctx, 42, blockAt); err != nil {
		t.Fatal(err)
	}

	// 封禁前签发的令牌 → 拒绝
	oldToken := blockAt.Add(-time.Hour)
	if !IsUserBlocked(ctx, 42, oldToken) {
		t.Fatal("封禁前签发的令牌应被拒绝")
	}
	// 封禁后（理论上不该签发）→ 放行
	if IsUserBlocked(ctx, 42, blockAt.Add(time.Hour)) {
		t.Fatal("封禁后签发的令牌不应被拒绝")
	}
	// 其他用户不受影响
	if IsUserBlocked(ctx, 43, oldToken) {
		t.Fatal("封禁不应影响其他用户")
	}

	_ = st.Unblock(ctx, 42)
	if IsUserBlocked(ctx, 42, oldToken) {
		t.Fatal("解封后应恢复")
	}
}

func TestIdentityMiddleware_BlockedUserRejected(t *testing.T) {
	st := NewMemUserBlockStore()
	SetUserBlockStore(st)
	t.Cleanup(func() { SetUserBlockStore(nil) })
	_ = st.Block(context.Background(), 7, time.Now())

	j := NewJWT("test-secret")
	token, err := j.GenerateWithRole(7, RoleUser)
	if err != nil {
		t.Fatal(err)
	}

	called := false
	h := IdentityMiddleware(j)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(200)
	}))
	req := httptest.NewRequest("GET", "/api/v1/user/me", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if called {
		t.Fatal("被封禁用户的请求不应到达 handler")
	}
	if w.Code != http.StatusForbidden {
		t.Fatalf("期望 403, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestIsUserBlocked_FailClosed(t *testing.T) {
	// 存储查询报错时必须拒绝（fail-closed）。
	SetUserBlockStore(errBlockStore{})
	t.Cleanup(func() { SetUserBlockStore(nil) })
	if !IsUserBlocked(context.Background(), 1, time.Now()) {
		t.Fatal("封禁存储不可用时必须 fail-closed")
	}
}

type errBlockStore struct{}

func (errBlockStore) Block(context.Context, int64, time.Time) error { return nil }
func (errBlockStore) Unblock(context.Context, int64) error          { return nil }
func (errBlockStore) BlockedAt(context.Context, int64) (time.Time, bool, error) {
	return time.Time{}, false, context.DeadlineExceeded
}
