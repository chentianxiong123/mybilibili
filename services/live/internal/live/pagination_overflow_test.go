package live

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestLivePagination_HugePageNoPanic 回归 FINDING-012（live 变体）：
// 直接调用真实 HTTP handler，而不是本地复刻 offset 计算。缺 page、
// page=2^31-1 等输入都必须被钳制，产生合法的非负 OFFSET，返回 200。
func TestLivePagination_HugePageNoPanic(t *testing.T) {
	cases := []struct {
		name       string
		path       string
		wantSize   int64
		wantOffset int64
	}{
		{"missing page with page_size", "/api/v1/live/room/list?page_size=20", 20, 0},
		{"normal", "/api/v1/live/room/list?page=1&page_size=20", 20, 0},
		{"huge page", "/api/v1/live/room/list?page=2147483647&page_size=20", 20, 19_999_980},
		{"page0 size0", "/api/v1/live/room/list?page=0&page_size=0", 20, 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h, mock := newTestLiveHandler(t)
			mock.ExpectQuery(`SELECT .+ FROM live_rooms WHERE status = .live.`).
				WithArgs(tc.wantSize, tc.wantOffset).
				WillReturnRows(roomRow())

			var rr *httptest.ResponseRecorder
			require.NotPanics(t, func() {
				rr = doLive(t, h, http.MethodGet, tc.path, "")
			}, "huge page must not panic")
			require.Equal(t, http.StatusOK, rr.Code, "pagination must not produce a DB error/500")
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}
