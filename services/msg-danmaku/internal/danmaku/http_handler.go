package danmaku

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	bvidpkg "mybilibili/pkg/bvid"
	"mybilibili/pkg/httputil"
)

type HTTPHandler struct {
	svc         *DanmakuService
	broadcaster *DanmakuBroadcaster
}

func NewHTTPHandler(svc *DanmakuService, broadcaster *DanmakuBroadcaster) *HTTPHandler {
	return &HTTPHandler{svc: svc, broadcaster: broadcaster}
}

func (h *HTTPHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("/api/v1/danmaku/send", h.handleSend)
	mux.HandleFunc("/api/v1/danmaku/video/", h.handleListByVideo)
	mux.HandleFunc("/api/v1/danmaku/batch-count", h.handleBatchCount)
	mux.HandleFunc("/api/v1/danmaku/trend", h.handleTrend)
	mux.HandleFunc("/api/v1/danmaku/", h.handleByPath)
	mux.HandleFunc("/api/v1/creator/danmaku/list", h.handleCreatorList)
	mux.HandleFunc("/api/v1/creator/danmaku/", h.handleCreatorByPath)
	mux.HandleFunc("/sse/danmaku", h.handleSSE)
}

func (h *HTTPHandler) handleSend(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		httputil.WriteError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	userID := httputil.GetUserIDFromHeader(r)
	if userID == 0 {
		httputil.WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var req struct {
		VideoID      int64   `json:"video_id"`
		ManuscriptID int64   `json:"manuscript_id"`
		Content      string  `json:"content"`
		Time         float64 `json:"time"`
		Color        string  `json:"color"`
		Mode         int32   `json:"mode"`
	}
	if !httputil.BindJSON(w, r, &req) {
		return
	}
	if req.VideoID <= 0 || strings.TrimSpace(req.Content) == "" {
		httputil.WriteError(w, http.StatusBadRequest, "video_id and content required")
		return
	}
	event, err := h.svc.Send(r.Context(), req.VideoID, req.ManuscriptID, userID, req.Content, req.Time, req.Color, req.Mode)
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "发送弹幕失败")
		return
	}
	// FINDING-039 修复：svc.Send 内部已 Broadcast（danmaku_service.go:39），
	// 此处不再二次广播（此前每 send 双广播）。
	httputil.WriteOK(w, event)
}

func (h *HTTPHandler) handleListByVideo(w http.ResponseWriter, r *http.Request) {
	videoIDStr := strings.TrimPrefix(r.URL.Path, "/api/v1/danmaku/video/")
	videoID, _ := strconv.ParseInt(videoIDStr, 10, 64)
	if videoID == 0 { // bvid（BV 号）回退解码
		if id, err := bvidpkg.Decode(videoIDStr); err == nil {
			videoID = id
		}
	}
	startTimeStr := r.URL.Query().Get("start_time")
	endTimeStr := r.URL.Query().Get("end_time")
	if startTimeStr != "" && endTimeStr != "" {
		startTime, _ := strconv.ParseFloat(startTimeStr, 64)
		endTime, _ := strconv.ParseFloat(endTimeStr, 64)
		events, _ := h.svc.ListByTimeRange(r.Context(), videoID, startTime, endTime)
		httputil.WriteOK(w, events)
		return
	}
	events, _ := h.svc.ListByVideo(r.Context(), videoID)
	httputil.WriteOK(w, events)
}

func (h *HTTPHandler) handleBatchCount(w http.ResponseWriter, r *http.Request) {
	idsStr := r.URL.Query().Get("ids")
	if idsStr == "" {
		httputil.WriteError(w, http.StatusBadRequest, "ids required")
		return
	}
	parts := strings.Split(idsStr, ",")
	ids := make([]int64, 0, len(parts))
	for _, p := range parts {
		id, _ := strconv.ParseInt(strings.TrimSpace(p), 10, 64)
		if id > 0 {
			ids = append(ids, id)
		}
	}
	counts, _ := h.svc.CountByManuscriptIDs(r.Context(), ids)
	httputil.WriteOK(w, counts)
}

func (h *HTTPHandler) handleTrend(w http.ResponseWriter, r *http.Request) {
	idsStr := r.URL.Query().Get("ids")
	startDate := r.URL.Query().Get("start_date")
	endDate := r.URL.Query().Get("end_date")
	if idsStr == "" {
		httputil.WriteError(w, http.StatusBadRequest, "ids required")
		return
	}
	parts := strings.Split(idsStr, ",")
	ids := make([]int64, 0, len(parts))
	for _, p := range parts {
		id, _ := strconv.ParseInt(strings.TrimSpace(p), 10, 64)
		if id > 0 {
			ids = append(ids, id)
		}
	}
	trend, _ := h.svc.Trend(r.Context(), ids, startDate, endDate)
	httputil.WriteOK(w, trend)
}

func (h *HTTPHandler) handleByPath(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/v1/danmaku/")
	parts := strings.Split(path, "/")
	if len(parts) == 0 {
		httputil.WriteError(w, http.StatusNotFound, "not found")
		return
	}
	id, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid id")
		return
	}
	if r.Method == http.MethodDelete {
		userID := httputil.GetUserIDFromHeader(r)
		if userID == 0 {
			httputil.WriteError(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		if err := h.svc.Delete(r.Context(), id, userID); err != nil {
			httputil.WriteError(w, http.StatusBadRequest, "删除失败")
			return
		}
		httputil.WriteOK(w, map[string]any{"status": "ok"})
		return
	}
	httputil.WriteError(w, http.StatusMethodNotAllowed, "method not allowed")
}

func (h *HTTPHandler) handleCreatorList(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserIDFromHeader(r)
	if userID == 0 {
		httputil.WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	videoIDStr := r.URL.Query().Get("video_id")
	page, size := httputil.ParsePageParams(r)
	var videoID int64
	if videoIDStr != "" {
		videoID, _ = strconv.ParseInt(videoIDStr, 10, 64)
	}
	list, total, err := h.svc.CreatorList(r.Context(), userID, videoID, page, size)
	if err != nil {
		log.Printf("[dpfx] CreatorList error: %v", err)
	}
	httputil.WriteOK(w, map[string]any{"list": list, "total": total})
}

func (h *HTTPHandler) handleCreatorByPath(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/v1/creator/danmaku/")
	id, _ := strconv.ParseInt(idStr, 10, 64)
	if r.Method == http.MethodDelete {
		userID := httputil.GetUserIDFromHeader(r)
		if userID == 0 {
			httputil.WriteError(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		if err := h.svc.CreatorDelete(r.Context(), id, userID); err != nil {
			httputil.WriteError(w, http.StatusBadRequest, "删除失败")
			return
		}
		httputil.WriteOK(w, map[string]any{"status": "ok"})
		return
	}
	httputil.WriteError(w, http.StatusMethodNotAllowed, "method not allowed")
}

func (h *HTTPHandler) handleSSE(w http.ResponseWriter, r *http.Request) {
	// FINDING-042 修复：弹幕 SSE 需用户身份（此前匿名可无限连接流式接收任意视频实时弹幕 → DoS）。
	if _, ok := httputil.RequireUser(w, r); !ok {
		return
	}
	videoIDStr := r.URL.Query().Get("video_id")
	videoID, err := strconv.ParseInt(videoIDStr, 10, 64)
	if err != nil {
		// bvid（BV 号）回退解码
		if id, derr := bvidpkg.Decode(videoIDStr); derr == nil {
			videoID = id
		} else {
			http.Error(w, "invalid video_id", 400)
			return
		}
	}
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming not supported", 500)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	ch, cancel := h.broadcaster.Subscribe(videoID)
	defer cancel()

	ctx := r.Context()
	for {
		select {
		case <-ctx.Done():
			return
		case event, ok := <-ch:
			if !ok {
				return
			}
			data, _ := json.Marshal(event)
			_, _ = fmt.Fprintf(w, "data: %s\n\n", data)
			flusher.Flush()
		case <-time.After(30 * time.Second):
			_, _ = fmt.Fprintf(w, ": keepalive\n\n")
			flusher.Flush()
		}
	}
}
