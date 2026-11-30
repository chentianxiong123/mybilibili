package tracking

import (
	"database/sql"
	"io"
	"net/http"
	"strconv"
	"time"

	"mybilibili/pkg/auth"
	"mybilibili/pkg/httputil"
)

// Handler 暴露两个端点：
//
//	POST /api/v1/track                 前端 SDK 批量上报（无需登录，未登录 user_id=0）
//	GET  /api/v1/admin/tracking/stats  运营查看近 7 天 event/page 分布（需管理员）
type Handler struct {
	store   *Store
	limiter *IPLimiter
	now     func() time.Time
}

func NewHandler(db *sql.DB, limiter *IPLimiter) *Handler {
	return newHandler(NewStore(db), limiter)
}

func newHandler(store *Store, limiter *IPLimiter) *Handler {
	if limiter == nil {
		limiter = NewIPLimiter(time.Minute, 60)
	}
	return &Handler{store: store, limiter: limiter, now: time.Now}
}

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("/api/v1/track", h.handleTrack)
	mux.HandleFunc("/api/v1/admin/tracking/stats", h.handleStats)
}

func (h *Handler) handleTrack(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		httputil.WriteError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	// 先限流再读 body：被刷的请求不消耗解析/DB 资源。
	ip := auth.ClientIPFromRequest(r)
	if !h.limiter.allow(r.Context(), ip, h.now()) {
		httputil.WriteError(w, http.StatusTooManyRequests, "too many tracking batches")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, MaxBodyBytes)
	body, err := io.ReadAll(r.Body)
	if err != nil {
		httputil.WriteError(w, http.StatusRequestEntityTooLarge, "body too large")
		return
	}
	raw, err := decodeEvents(body)
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	// 身份/IP/UA 全部服务端补齐，忽略请求体里可能夹带的同名伪字段。
	events, err := validateEvents(raw, h.now(), httputil.GetUserIDFromHeader(r),
		ip, r.UserAgent())
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.store.Insert(r.Context(), events); err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "tracking write failed")
		return
	}
	httputil.WriteOK(w, map[string]any{"accepted": len(events)})
}

func (h *Handler) handleStats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		httputil.WriteError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if _, ok := httputil.RequireAdmin(w, r); !ok {
		return
	}
	days := 7
	if raw := r.URL.Query().Get("days"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 || n > 30 {
			httputil.WriteError(w, http.StatusBadRequest, "days must be between 1 and 30")
			return
		}
		days = n
	}
	rows, err := h.store.Stats(r.Context(), days)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "查询埋点统计失败")
		return
	}
	httputil.WriteOK(w, map[string]any{
		"days": days,
		"rows": rows,
	})
}
