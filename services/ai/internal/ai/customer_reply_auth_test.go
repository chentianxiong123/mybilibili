package ai

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// 回归测试（越权漏洞 2）：/api/v1/ai/customer/{id}/reply 与 /resolve
// 不在 AdminPathGuard 覆盖范围内，必须在 handler 内校验 X-Admin-Id。
// 匿名或普通用户（只有 X-User-Id）都应 401，不能往会话里插回复或改状态。

func assertAIUnauthorized(t *testing.T, rr *httptest.ResponseRecorder) {
	t.Helper()
	assert.Equal(t, http.StatusUnauthorized, rr.Code, "body=%s", rr.Body.String())
	var resp map[string]any
	require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &resp))
	assert.Equal(t, float64(http.StatusUnauthorized), resp["code"], "body=%s", rr.Body.String())
}

func TestCustomerReply_AnonymousRejected(t *testing.T) {
	h, mock := newTestHandler(t)
	mux := http.NewServeMux()
	h.Register(mux)

	rr := doAI(t, mux, http.MethodPost, "/api/v1/ai/customer/1/reply", `{"content":"免费领福利"}`)
	assertAIUnauthorized(t, rr)
	// 没有任何 SQL 被执行（没有 INSERT INTO ai_chat_messages）。
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestCustomerResolve_AnonymousRejected(t *testing.T) {
	h, mock := newTestHandler(t)
	mux := http.NewServeMux()
	h.Register(mux)

	rr := doAI(t, mux, http.MethodPost, "/api/v1/ai/customer/1/resolve", "")
	assertAIUnauthorized(t, rr)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestCustomerReply_NormalUserRejected(t *testing.T) {
	h, mock := newTestHandler(t)
	mux := http.NewServeMux()
	h.Register(mux)

	// getAdminID 只认 X-Admin-Id；X-User-Id=7 不得被当作管理员 ID 回退使用。
	rr := doAIUser(t, mux, http.MethodPost, "/api/v1/ai/customer/1/reply", `{"content":"广告"}`, 7)
	assertAIUnauthorized(t, rr)
	assert.NoError(t, mock.ExpectationsWereMet())
}
