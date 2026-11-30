package studio

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"mybilibili/pkg/httputil"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("/api/v1/studio/health", h.handleHealth)
	mux.HandleFunc("/api/v1/studio/export-tasks", h.handleCreateTask)
	mux.HandleFunc("/api/v1/studio/export-tasks/", h.handleTaskByID)
	mux.HandleFunc("/api/v1/studio/assets/upload", h.handleAssetUpload)
}

func (h *Handler) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"ok"}`))
}

func (h *Handler) handleCreateTask(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		httputil.WriteError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	// 匿名（GetUserIDFromHeader 返回 0）不得创建任务。
	userID, ok := httputil.RequireUser(w, r)
	if !ok {
		return
	}
	var req struct {
		ProjectID string `json:"projectId"`
	}
	json.NewDecoder(r.Body).Decode(&req)
	if req.ProjectID == "" {
		httputil.WriteError(w, http.StatusBadRequest, "projectId required")
		return
	}
	t, err := h.svc.CreateTask(r.Context(), userID, req.ProjectID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}
	httputil.WriteOK(w, t)
}

func (h *Handler) handleTaskByID(w http.ResponseWriter, r *http.Request) {
	// 读/改任务都必须带身份：uid 用于按归属过滤，查不到统一 404，避免泄露任务是否存在。
	userID, ok := httputil.RequireUser(w, r)
	if !ok {
		return
	}
	taskID := strings.TrimPrefix(r.URL.Path, "/api/v1/studio/export-tasks/")
	if strings.HasSuffix(taskID, "/cancel") {
		if r.Method != "POST" {
			httputil.WriteError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		taskID = strings.TrimSuffix(taskID, "/cancel")
		cancelled, err := h.svc.CancelTask(r.Context(), taskID, userID)
		if err != nil || !cancelled {
			httputil.WriteError(w, http.StatusNotFound, "not found")
			return
		}
		httputil.WriteOK(w, map[string]any{"status": "ok"})
		return
	}
	if r.Method != "GET" {
		httputil.WriteError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	t, err := h.svc.GetTask(r.Context(), taskID, userID)
	if err != nil {
		httputil.WriteError(w, http.StatusNotFound, "not found")
		return
	}
	httputil.WriteOK(w, t)
}

func (h *Handler) handleAssetUpload(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserIDFromHeader(r)
	if err := r.ParseMultipartForm(50 << 20); err != nil { //nolint:gosec // G120: 已显式限制上限
		http.Error(w, "parse form: "+err.Error(), 400)
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "file required", 400)
		return
	}
	defer file.Close() //nolint:errcheck // defer 关闭/回滚
	assetType := r.FormValue("type")
	taskID, _ := strconv.ParseInt(r.FormValue("task_id"), 10, 64)
	url, err := h.svc.UploadAsset(r.Context(), userID, taskID, assetType, header.Filename, file)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	json.NewEncoder(w).Encode(map[string]interface{}{"status": "uploaded", "url": url})
}
