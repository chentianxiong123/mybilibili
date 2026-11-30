package manuscript

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestManuscriptPagination_HugePageNoPanic 回归 FINDING-012：
// 不再本地复刻分页算式，而是直接调用真实 handler。page=2^31-1 时
// ParsePageParams/SafePage 必须把 page 钳制到 1e6，避免 int32 乘法溢出
// 产生负的切片下标；响应应为 200、空列表、被钳制后的 page。
func TestManuscriptPagination_HugePageNoPanic(t *testing.T) {
	cases := []struct {
		name string
		call func(h *ManuscriptHTTPHandler, w http.ResponseWriter, r *http.Request)
		url  string
	}{
		{"collections", (*ManuscriptHTTPHandler).handleMyCollections, "/api/v1/manuscript/user/collections?page=2147483647&page_size=50"},
		{"likes", (*ManuscriptHTTPHandler).handleMyLikes, "/api/v1/manuscript/user/likes?page=2147483647&page_size=50"},
		{"coins", (*ManuscriptHTTPHandler).handleMyCoins, "/api/v1/manuscript/user/coins?page=2147483647&page_size=50"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := newHTTPHandlerWithInteract(t)
			m.interact.ExpectQuery(`SELECT target_id FROM user_interactions`).
				WillReturnRows(sqlmock.NewRows([]string{"target_id"}).AddRow(int64(3)))

			req := httptest.NewRequest(http.MethodGet, tc.url, nil)
			req.Header.Set("X-User-Id", "10")
			w := httptest.NewRecorder()

			require.NotPanics(t, func() { tc.call(m.h, w, req) }, "huge page must not panic")
			require.Equal(t, http.StatusOK, w.Code)

			var resp struct {
				Code int `json:"code"`
				Data struct {
					List  []json.RawMessage `json:"list"`
					Total int               `json:"total"`
					Page  int32             `json:"page"`
					Size  int32             `json:"size"`
				} `json:"data"`
			}
			require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
			assert.Equal(t, 200, resp.Code)
			assert.Empty(t, resp.Data.List, "page far beyond the data must be empty")
			assert.Equal(t, int32(1_000_000), resp.Data.Page, "page must be clamped")
			assert.Equal(t, int32(50), resp.Data.Size)
			assert.Equal(t, 1, resp.Data.Total)
			require.NoError(t, m.interact.ExpectationsWereMet())
		})
	}
}
