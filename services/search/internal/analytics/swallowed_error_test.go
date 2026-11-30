package analytics

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// 回归测试：仓库层必须把 DB 错误向上传递，handler 才能把错误转成 HTTP 500，
// 而不是用一份全零数据伪装成功（原先此处吞掉错误，测试反过来钉死 200）。
func TestCorrectness_Overview_DBError_Returns500(t *testing.T) {
	h, mock := newTestHandler(t)

	// 首个（聚合）查询失败 -> 仓库返回错误 -> handler 返回 500。
	mock.ExpectQuery(`SELECT COALESCE\(SUM\(view_count\)`).WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/creator/stats/overview?days=7", nil)
	req.Header.Set("X-User-Id", "42")
	rr := httptest.NewRecorder()

	h.handleOverview(rr, req)

	require.Equal(t, http.StatusInternalServerError, rr.Code, "DB error in Overview must surface as 500")
	assert.NoError(t, mock.ExpectationsWereMet())
}
