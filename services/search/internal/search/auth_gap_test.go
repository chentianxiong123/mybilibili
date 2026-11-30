package search

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"mybilibili/pkg/auth"
)

// realMux builds the exact middleware stack from cmd/search/main.go:
// auth.IdentityMiddleware(jwt)(auth.AdminPathGuard(mux)), no bearer token.
func realMux(h *Handler) http.Handler {
	mux := http.NewServeMux()
	h.Register(mux)
	return auth.IdentityMiddleware(auth.NewJWT("dev-secret"))(auth.AdminPathGuard(mux))
}

func anonRequest(method, path, body string) *http.Request {
	var rdr io.Reader
	if body != "" {
		rdr = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, path, rdr)
	// no X-User-Id / X-Admin-Id / bearer token
	return req
}

// FINDING A3（已修复）：POST /api/v1/search/hot/increment 曾是匿名可写的刷榜入口。
// handleHotIncrement 现在在方法检查后调用 httputil.RequireAdmin；该路径虽然不在
// AdminPathGuard 的 adminOnlyPrefixes 内，handler 内也已强制校验 X-Admin-Id。
func TestAuthGap_HotIncrement_AnonymousRejected(t *testing.T) {
	h, _ := newTestHandler(t) // hotRepo nil => 通过鉴权后是 no-op，但匿名必须在鉴权处被拦下
	rr := httptest.NewRecorder()

	realMux(h).ServeHTTP(rr, anonRequest(http.MethodPost, "/api/v1/search/hot/increment", `{"keyword":"golang"}`))

	assert.Equal(t, http.StatusUnauthorized, rr.Code,
		"匿名 POST /search/hot/increment 必须 401（RequireAdmin），不得刷热搜词频")
}

// FINDING A4: POST /api/v1/search/hot/clean-expired is an unauthenticated
// mutation. handleCleanExpired (search_handler.go:178-185) has no auth check
// and the path is not protected by AdminPathGuard (require_admin.go documents it
// as an internal-cron path but does not enforce any token/secret). Any anonymous
// caller can prune hot-search entries (removes everything beyond the top-100).
func TestAuthGap_HotCleanExpired_AnonymousReachable(t *testing.T) {
	h, _ := newTestHandler(t)
	rr := httptest.NewRecorder()

	realMux(h).ServeHTTP(rr, anonRequest(http.MethodPost, "/api/v1/search/hot/clean-expired", ""))

	assert.Equal(t, http.StatusUnauthorized, rr.Code, "FINDING-036 修复: unauthenticated POST /search/hot/clean-expired 应 401")
}

// NEGATIVE CONTROL: hot/keyword, hot/rank, hot/score and hot/delete ARE
// protected by AdminPathGuard via the adminOnlyPrefixes list in
// shared/pkg/auth/require_admin.go, even though their paths do not contain
// "/admin/". These are therefore NOT auth gaps. The task's stated premise
// ("AdminPathGuard only intercepts /admin/") is stale: the guard is broader.
func TestAdminGuard_ProtectsHotAdminMutations(t *testing.T) {
	cases := []struct {
		method string
		path   string
		body   string
	}{
		{http.MethodPost, "/api/v1/search/hot/keyword", `{"keyword":"g","score":1,"rank":1}`},
		{http.MethodPut, "/api/v1/search/hot/rank", `{"keyword":"g","rank":1}`},
		{http.MethodPut, "/api/v1/search/hot/score", `{"keyword":"g","score":1}`},
		{http.MethodDelete, "/api/v1/search/hot/delete", `{"keyword":"g"}`},
		{http.MethodGet, "/api/v1/search/hot/get?keyword=g", ""},
		{http.MethodGet, "/api/v1/search/hot/score-get?keyword=g", ""},
	}
	h, _ := newTestHandler(t)
	for _, c := range cases {
		rr := httptest.NewRecorder()
		realMux(h).ServeHTTP(rr, anonRequest(c.method, c.path, c.body))
		assert.Equal(t, http.StatusUnauthorized, rr.Code,
			"anonymous %s %s should be blocked by AdminPathGuard (X-Admin-Id required)", c.method, c.path)
	}
}
