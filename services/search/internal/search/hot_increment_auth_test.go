package search

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// 回归测试（越权漏洞 3）：POST /api/v1/search/hot/increment 是刷热搜词频的
// 管理操作，路径不在 AdminPathGuard 覆盖范围内，必须在 handler 内 RequireAdmin。
// 匿名 / 普通登录用户都必须 401；只有管理员能真正写入热度。

func postHotIncrement(t *testing.T, h *Handler, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	mux := http.NewServeMux()
	h.Register(mux)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/search/hot/increment",
		strings.NewReader(`{"keyword":"golang"}`))
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	return rr
}

func assertSearchUnauthorized(t *testing.T, rr *httptest.ResponseRecorder) {
	t.Helper()
	assert.Equal(t, http.StatusUnauthorized, rr.Code, "body=%s", rr.Body.String())
	var resp map[string]any
	require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &resp))
	assert.Equal(t, float64(http.StatusUnauthorized), resp["code"], "body=%s", rr.Body.String())
}

func TestHotIncrementAuth_AnonymousRejected(t *testing.T) {
	h, _, mr := newTestHandlerWithHotRepo(t)

	rr := postHotIncrement(t, h, nil)
	assertSearchUnauthorized(t, rr)

	// 没有任何热度写入：匿名刷榜不得生效。
	_, err := mr.ZScore("hot_search:rank", "golang")
	assert.Error(t, err, "匿名请求不得修改 hot_search:rank")
}

func TestHotIncrementAuth_NormalUserRejected(t *testing.T) {
	h, _, mr := newTestHandlerWithHotRepo(t)

	// RequireAdmin 只认 X-Admin-Id；普通用户身份不应提权。
	rr := postHotIncrement(t, h, map[string]string{"X-User-Id": "7"})
	assertSearchUnauthorized(t, rr)

	_, err := mr.ZScore("hot_search:rank", "golang")
	assert.Error(t, err, "普通用户请求不得修改 hot_search:rank")
}

func TestHotIncrementAuth_AdminSucceeds(t *testing.T) {
	h, _, mr := newTestHandlerWithHotRepo(t)

	rr := postHotIncrement(t, h, map[string]string{"X-Admin-Id": "1"})
	assert.Equal(t, http.StatusOK, rr.Code, "body=%s", rr.Body.String())

	score, err := mr.ZScore("hot_search:rank", "golang")
	require.NoError(t, err, "管理员请求应写入热度")
	assert.Positive(t, score)
}
