package portal

import (
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"mybilibili/pkg/httputil"
)

type PermissionChecker interface {
	CheckPermission(*http.Request, string) (int64, bool)
}
type Handler struct {
	repo        *Repository
	permissions PermissionChecker
}

func NewHandler(repo *Repository, permissions PermissionChecker) *Handler {
	return &Handler{repo: repo, permissions: permissions}
}
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("/api/v1/portal/videos", h.videos)
	mux.HandleFunc("/api/v1/portal/entries", h.list)
	mux.HandleFunc("/api/v1/portal/activities/", h.participate)
	mux.HandleFunc("/api/v1/admin/portal/entries", h.admin)
}
func validKind(kind string) bool {
	return kind == "activity" || kind == "course" || kind == "announcement" || kind == "rule"
}
func (h *Handler) list(w http.ResponseWriter, r *http.Request) { h.listEntries(w, r, false) }
func (h *Handler) listEntries(w http.ResponseWriter, r *http.Request, admin bool) {
	if r.Method != http.MethodGet {
		httputil.WriteError(w, 405, "method not allowed")
		return
	}
	kind := r.URL.Query().Get("kind")
	if !validKind(kind) {
		httputil.WriteError(w, 400, "invalid kind")
		return
	}
	uid := httputil.GetUserIDFromHeader(r)
	mine := r.URL.Query().Get("mine") == "true"
	if mine && uid == 0 {
		httputil.WriteError(w, 401, "请先登录")
		return
	}
	page, size := httputil.ParsePageParams(r)
	if page > 100000 {
		httputil.WriteError(w, 400, "page too large")
		return
	}
	list, total, err := h.repo.List(r.Context(), kind, admin, mine, uid, int(page), int(size))
	if err != nil {
		httputil.WriteError(w, 500, "内容加载失败")
		return
	}
	httputil.WriteOK(w, map[string]any{"list": list, "total": total, "page": page, "size": size})
}

func validate(e *Entry) error {
	e.Title = strings.TrimSpace(e.Title)
	if !validKind(e.Kind) || e.ID < 0 || e.Title == "" || utf8.RuneCountInString(e.Title) > 120 {
		return errors.New("类型或标题无效")
	}
	if utf8.RuneCountInString(e.Category) > 40 || len(e.Content) > 60000 || len(e.Summary) > 2000 || len(e.Tags) > 8 {
		return errors.New("内容过长")
	}
	for _, tag := range e.Tags {
		if utf8.RuneCountInString(tag) > 30 {
			return errors.New("标签过长")
		}
	}
	if e.Tags == nil {
		e.Tags = []string{}
	}
	// Local media only: editorial links must never send users to the official site.
	if e.CoverURL != "" && (!strings.HasPrefix(e.CoverURL, "/uploads/") || strings.ContainsAny(e.CoverURL, "\\?#") || strings.Contains(e.CoverURL, "..")) {
		return errors.New("封面请使用本站 /uploads/ 图片地址")
	}
	if e.StartsAt != nil && e.EndsAt != nil && !e.EndsAt.After(*e.StartsAt) {
		return errors.New("结束时间必须晚于开始时间")
	}
	if e.ManuscriptID != nil && *e.ManuscriptID <= 0 {
		return errors.New("关联稿件无效")
	}
	if e.Kind == "course" && e.Published && e.ManuscriptID == nil {
		return errors.New("发布课程前请关联本站已发布稿件")
	}
	return nil
}

func (h *Handler) admin(w http.ResponseWriter, r *http.Request) {
	if h.permissions == nil {
		httputil.WriteError(w, 403, "forbidden")
		return
	}
	if _, ok := h.permissions.CheckPermission(r, "operation:manage"); !ok {
		httputil.WriteError(w, 403, "forbidden")
		return
	}
	if r.Method == http.MethodGet {
		h.listEntries(w, r, true)
		return
	}
	if r.Method != http.MethodPost && r.Method != http.MethodPut {
		httputil.WriteError(w, 405, "method not allowed")
		return
	}
	var e Entry
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 100000))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&e); err != nil {
		httputil.WriteError(w, 400, "invalid body")
		return
	}
	if decoder.Decode(&struct{}{}) != io.EOF {
		httputil.WriteError(w, 400, "invalid body")
		return
	}
	if (r.Method == http.MethodPost && e.ID != 0) || (r.Method == http.MethodPut && e.ID == 0) {
		httputil.WriteError(w, 400, "invalid id")
		return
	}
	if err := validate(&e); err != nil {
		httputil.WriteError(w, 400, err.Error())
		return
	}
	if err := h.repo.Save(r.Context(), &e); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			httputil.WriteError(w, 404, "not found")
		} else if errors.Is(err, ErrUnpublishedVideo) {
			httputil.WriteError(w, 400, err.Error())
		} else {
			httputil.WriteError(w, 500, "保存失败")
		}
		return
	}
	httputil.WriteOK(w, map[string]any{"id": e.ID})
}

func (h *Handler) participate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost && r.Method != http.MethodDelete {
		httputil.WriteError(w, 405, "method not allowed")
		return
	}
	uid, ok := httputil.RequireUser(w, r)
	if !ok {
		return
	}
	path := strings.TrimPrefix(r.URL.Path, "/api/v1/portal/activities/")
	if !strings.HasSuffix(path, "/participation") {
		httputil.WriteError(w, 404, "not found")
		return
	}
	id, err := strconv.ParseInt(strings.TrimSuffix(path, "/participation"), 10, 64)
	if err != nil || id <= 0 {
		httputil.WriteError(w, 400, "invalid id")
		return
	}
	if err = h.repo.Participate(r.Context(), id, uid, r.Method == http.MethodPost); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			httputil.WriteError(w, 404, "not found")
		} else if errors.Is(err, ErrActivityClosed) {
			httputil.WriteError(w, 409, err.Error())
		} else {
			httputil.WriteError(w, 500, "操作失败")
		}
		return
	}
	httputil.WriteOK(w, map[string]any{"joined": r.Method == http.MethodPost})
}
