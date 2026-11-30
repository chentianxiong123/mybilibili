package studio

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// 回归测试（越权漏洞 1）：studio 导出任务必须按登录用户隔离。
// 匿名（X-User-Id 缺失/为 0）一律 401；别人的任务按"查不到"处理返回 404，
// 不泄露任务是否存在。

func assertHTTPStatusAndCode(t *testing.T, rec *httptest.ResponseRecorder, wantCode int) {
	t.Helper()
	assert.Equal(t, wantCode, rec.Code, "body=%s", rec.Body.String())
	var resp map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	assert.Equal(t, float64(wantCode), resp["code"], "body=%s", rec.Body.String())
}

func TestExportTaskAuth_AnonymousCreateRejected(t *testing.T) {
	h, mock := newTestHandler(t)
	mux := http.NewServeMux()
	h.Register(mux)

	// 未登录（无 X-User-Id）POST 创建任务必须 401；不应触达数据库。
	rec := doReq(t, mux, http.MethodPost, "/api/v1/studio/export-tasks",
		map[string]string{"projectId": "proj-x"}, nil)
	assertHTTPStatusAndCode(t, rec, http.StatusUnauthorized)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestExportTaskAuth_AnonymousGetRejected(t *testing.T) {
	h, mock := newTestHandler(t)
	mux := http.NewServeMux()
	h.Register(mux)

	// 匿名读任务详情必须 401，不能靠 taskID 直接读到别人的任务。
	rec := doReq(t, mux, http.MethodGet, "/api/v1/studio/export-tasks/5", nil, nil)
	assertHTTPStatusAndCode(t, rec, http.StatusUnauthorized)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestExportTaskAuth_AnonymousCancelRejected(t *testing.T) {
	h, mock := newTestHandler(t)
	mux := http.NewServeMux()
	h.Register(mux)

	// 匿名取消任务必须 401；不应触发 UPDATE。
	rec := doReq(t, mux, http.MethodPost, "/api/v1/studio/export-tasks/5/cancel", nil, nil)
	assertHTTPStatusAndCode(t, rec, http.StatusUnauthorized)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestExportTaskAuth_CrossUserGetReturns404(t *testing.T) {
	h, mock := newTestHandler(t)
	mux := http.NewServeMux()
	h.Register(mux)

	// 任务属于 uid=10；uid=11 即便知道 id 也查不到（SQL 带 uid 过滤，返回 no rows）。
	mock.ExpectQuery(`SELECT.*FROM operation_tasks WHERE id = \$1 AND operator_id = \$2`).
		WithArgs("5", int64(11)).
		WillReturnError(sql.ErrNoRows)

	rec := doReq(t, mux, http.MethodGet, "/api/v1/studio/export-tasks/5", nil, map[string]string{
		"X-User-Id": "11",
	})
	assertHTTPStatusAndCode(t, rec, http.StatusNotFound)
	assert.NotContains(t, rec.Body.String(), "studio_proj")
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestExportTaskAuth_CrossUserCancelReturns404(t *testing.T) {
	h, mock := newTestHandler(t)
	mux := http.NewServeMux()
	h.Register(mux)

	// 任务属于 uid=10；uid=11 的取消请求命中 0 行，必须按"查不到"返回 404。
	mock.ExpectExec(`UPDATE operation_tasks SET status = 'CANCELLED' WHERE id = \$1 AND operator_id = \$2`).
		WithArgs("5", int64(11)).
		WillReturnResult(sqlmock.NewResult(0, 0))

	rec := doReq(t, mux, http.MethodPost, "/api/v1/studio/export-tasks/5/cancel", nil, map[string]string{
		"X-User-Id": "11",
	})
	assertHTTPStatusAndCode(t, rec, http.StatusNotFound)
	assert.NoError(t, mock.ExpectationsWereMet())
}
