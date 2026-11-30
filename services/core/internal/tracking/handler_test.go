package tracking

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
)

var handlerNow = time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)

func newTestHandler(t *testing.T) (*Handler, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { db.Close() })
	h := NewHandler(db, NewIPLimiter(time.Minute, 60))
	h.now = func() time.Time { return handlerNow }
	return h, mock
}

func postTrack(body string) *http.Request {
	r := httptest.NewRequest(http.MethodPost, "/api/v1/track", strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("User-Agent", "test-agent")
	r.Header.Set("X-User-Id", "42")
	return r
}

func TestHandleTrackSuccess(t *testing.T) {
	h, mock := newTestHandler(t)
	mock.ExpectPrepare(`INSERT INTO user_events`).
		ExpectExec().
		WithArgs("page_view", "/", "", `{}`, int64(42), "s1", "192.0.2.1", "test-agent", handlerNow).
		WillReturnResult(sqlmock.NewResult(1, 1))

	w := httptest.NewRecorder()
	h.handleTrack(w, postTrack(`[{"event":"page_view","page":"/","session_id":"s1","occurred_at":"2026-11-30T12:00:00Z"}]`))
	require.Equal(t, http.StatusOK, w.Code)
	var resp struct {
		Code int `json:"code"`
		Data struct {
			Accepted int `json:"accepted"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	require.Equal(t, 200, resp.Code)
	require.Equal(t, 1, resp.Data.Accepted)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestHandleTrackValidation(t *testing.T) {
	tests := []struct {
		name   string
		body   string
		status int
	}{
		{"invalid event", `[{"event":"hack","page":"/"}]`, http.StatusBadRequest},
		{"missing page", `[{"event":"click"}]`, http.StatusBadRequest},
		{"future time", `[{"event":"click","page":"/","occurred_at":"2026-11-30T12:10:00Z"}]`, http.StatusBadRequest},
		{"old time", `[{"event":"click","page":"/","occurred_at":"2026-11-20T12:00:00Z"}]`, http.StatusBadRequest},
		{"oversized props", `[{"event":"click","page":"/","props":"` + strings.Repeat("x", MaxPropsBytes+1) + `"}]`, http.StatusBadRequest},
		{"empty batch", `[]`, http.StatusBadRequest},
		{"bad json", `{oops`, http.StatusBadRequest},
		{"body too large", strings.Repeat("x", MaxBodyBytes+1), http.StatusRequestEntityTooLarge},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h, mock := newTestHandler(t)
			w := httptest.NewRecorder()
			h.handleTrack(w, postTrack(tt.body))
			require.Equal(t, tt.status, w.Code)
			require.NoError(t, mock.ExpectationsWereMet(), "invalid request must not touch DB")
		})
	}
}

func TestHandleTrackBatchLimit(t *testing.T) {
	h, mock := newTestHandler(t)
	events := make([]string, MaxBatchSize+1)
	for i := range events {
		events[i] = `{"event":"click","page":"/"}`
	}
	w := httptest.NewRecorder()
	h.handleTrack(w, postTrack(`[`+strings.Join(events, ",")+`]`))
	require.Equal(t, http.StatusBadRequest, w.Code)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestHandleTrackRateLimit(t *testing.T) {
	h, mock := newTestHandler(t)
	h.limiter = NewIPLimiter(time.Minute, 2)
	prep := mock.ExpectPrepare(`INSERT INTO user_events`)
	prep.ExpectExec().WillReturnResult(sqlmock.NewResult(1, 1))
	prep2 := mock.ExpectPrepare(`INSERT INTO user_events`)
	prep2.ExpectExec().WillReturnResult(sqlmock.NewResult(2, 1))

	for i := 0; i < 2; i++ {
		w := httptest.NewRecorder()
		h.handleTrack(w, postTrack(`[{"event":"click","page":"/"}]`))
		require.Equal(t, http.StatusOK, w.Code)
	}
	w := httptest.NewRecorder()
	h.handleTrack(w, postTrack(`[{"event":"click","page":"/"}]`))
	require.Equal(t, http.StatusTooManyRequests, w.Code)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestHandleTrackMethod(t *testing.T) {
	h, _ := newTestHandler(t)
	w := httptest.NewRecorder()
	h.handleTrack(w, httptest.NewRequest(http.MethodGet, "/api/v1/track", nil))
	require.Equal(t, http.StatusMethodNotAllowed, w.Code)
}

func TestHandleStats(t *testing.T) {
	h, mock := newTestHandler(t)

	// 非管理员 401，且不查库。
	w := httptest.NewRecorder()
	h.handleStats(w, httptest.NewRequest(http.MethodGet, "/api/v1/admin/tracking/stats", nil))
	require.Equal(t, http.StatusUnauthorized, w.Code)

	mock.ExpectQuery(`SELECT event, page, COUNT\(\*\) FROM user_events`).
		WithArgs(7).
		WillReturnRows(sqlmock.NewRows([]string{"event", "page", "count"}).
			AddRow("page_view", "/", int64(120)))
	r := httptest.NewRequest(http.MethodGet, "/api/v1/admin/tracking/stats?days=7", nil)
	r.Header.Set("X-Admin-Id", "9")
	w = httptest.NewRecorder()
	h.handleStats(w, r)
	require.Equal(t, http.StatusOK, w.Code)
	require.True(t, bytes.Contains(w.Body.Bytes(), []byte(`"page_view"`)))
	require.NoError(t, mock.ExpectationsWereMet())

	for _, q := range []string{"?days=0", "?days=31", "?days=abc"} {
		w = httptest.NewRecorder()
		r := httptest.NewRequest(http.MethodGet, "/api/v1/admin/tracking/stats"+q, nil)
		r.Header.Set("X-Admin-Id", "9")
		h.handleStats(w, r)
		require.Equal(t, http.StatusBadRequest, w.Code)
	}
	w = httptest.NewRecorder()
	r = httptest.NewRequest(http.MethodPost, "/api/v1/admin/tracking/stats", nil)
	r.Header.Set("X-Admin-Id", "9")
	h.handleStats(w, r)
	require.Equal(t, http.StatusMethodNotAllowed, w.Code)
}

func TestRegister(t *testing.T) {
	h, _ := newTestHandler(t)
	mux := http.NewServeMux()
	h.Register(mux)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/v1/track", strings.NewReader(`[]`)))
	require.Equal(t, http.StatusBadRequest, w.Code, "route should be registered on mux")
}
