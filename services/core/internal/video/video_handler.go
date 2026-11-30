package video

import (
	"database/sql"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"mybilibili/pkg/abstraction"
	"mybilibili/pkg/httputil"
	"mybilibili/pkg/imageutil"
)

func writeJSON(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	json.NewEncoder(w).Encode(map[string]interface{}{"code": 200, "data": data, "message": "ok"})
}

type Handler struct {
	svc     *Service
	storage *abstraction.MinioStorageService
}

func NewHandler(svc *Service, storage *abstraction.MinioStorageService) *Handler {
	return &Handler{svc: svc, storage: storage}
}

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("/api/v1/video/", h.handleVideo)
	mux.HandleFunc("/api/v1/category", h.handleCategory)
	mux.HandleFunc("/api/v1/category/", h.handleCategoryByID)
	mux.HandleFunc("/api/v1/banner/", h.handleBanner)
	mux.HandleFunc("/api/v1/banner-images/", h.handleBannerImages)
	mux.HandleFunc("/api/v1/statistics", h.handleStatistics)
	mux.HandleFunc("/api/v1/statistics/", h.handleStatisticsByPath)
}

func (h *Handler) handleVideo(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/v1/video/")
	parts := strings.Split(path, "/")
	if len(parts) == 0 || parts[0] == "" {
		writeJSON(w, map[string]any{"code": 404, "message": "not found"})
		return
	}
	id, _ := strconv.ParseInt(parts[0], 10, 64)
	if len(parts) == 1 && r.Method == "GET" {
		v, err := h.svc.GetVideo(r.Context(), id)
		if err != nil {
			writeJSON(w, map[string]any{"code": 404, "message": "not found"})
			return
		}
		writeJSON(w, v)
	} else if len(parts) >= 2 && parts[1] == "manuscript" {
		msID, _ := strconv.ParseInt(parts[0], 10, 64)
		list, _ := h.svc.ListByManuscript(r.Context(), msID)
		writeJSON(w, list)
	} else if len(parts) >= 3 && parts[0] == "user" && parts[2] == "ids" && r.Method == "GET" {
		uid, _ := strconv.ParseInt(parts[1], 10, 64)
		ids, _ := h.svc.ListUserManuscriptIDs(r.Context(), uid)
		writeJSON(w, ids)
	} else if len(parts) >= 3 && parts[0] == "user" && parts[2] == "video-ids" && r.Method == "GET" {
		uid, _ := strconv.ParseInt(parts[1], 10, 64)
		ids, _ := h.svc.ListUserVideoIDs(r.Context(), uid)
		writeJSON(w, ids)
	} else {
		writeJSON(w, map[string]any{"code": 404, "message": "not found"})
	}
}

func (h *Handler) handleCategory(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		list, _ := h.svc.ListCategories(r.Context())
		writeJSON(w, list)
	} else if r.Method == "POST" {
		// FINDING-023 修复：分类创建是管理操作，需 admin 身份（此前未认证者可建分类）。
		if _, ok := httputil.RequireAdmin(w, r); !ok {
			return
		}
		var req struct {
			Name      string `json:"name"`
			Icon      string `json:"icon"`
			SortOrder int32  `json:"sort_order"`
			ParentID  int64  `json:"parent_id"`
		}
		json.NewDecoder(r.Body).Decode(&req)
		if req.Name == "" {
			writeJSON(w, map[string]any{"code": 400, "message": "name required"})
			return
		}
		_ = h.svc.CreateCategory(r.Context(), req.Name, req.ParentID, req.SortOrder)
		writeJSON(w, map[string]any{"status": "ok"})
	}
}

func (h *Handler) handleCategoryByID(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(strings.TrimPrefix(r.URL.Path, "/api/v1/category/"), 10, 64)
	switch r.Method {
	case "GET":
		c, err := h.svc.repo.GetCategoryByID(r.Context(), id)
		if err != nil {
			writeJSON(w, map[string]any{"code": 404, "message": "not found"})
			return
		}
		writeJSON(w, c)
	case "PUT":
		// FINDING-023 修复：改分类是管理操作，需 admin。
		if _, ok := httputil.RequireAdmin(w, r); !ok {
			return
		}
		var req struct {
			Name      string `json:"name"`
			ParentID  int64  `json:"parent_id"`
			SortOrder int32  `json:"sort_order"`
		}
		json.NewDecoder(r.Body).Decode(&req)
		if _, err := h.svc.repo.GetCategoryByID(r.Context(), id); err != nil {
			writeJSON(w, map[string]any{"code": 404, "message": "category not found"})
			return
		}
		if err := h.svc.UpdateCategory(r.Context(), id, req.Name, req.ParentID, req.SortOrder); err != nil {
			writeJSON(w, map[string]any{"code": 500, "message": err.Error()})
			return
		}
		writeJSON(w, map[string]any{"status": "ok"})
	case "DELETE":
		// FINDING-023 修复：删分类是管理操作，需 admin。
		if _, ok := httputil.RequireAdmin(w, r); !ok {
			return
		}
		if _, err := h.svc.repo.GetCategoryByID(r.Context(), id); err != nil {
			writeJSON(w, map[string]any{"code": 404, "message": "category not found"})
			return
		}
		_ = h.svc.DeleteCategory(r.Context(), id)
		writeJSON(w, map[string]any{"status": "ok"})
	}
}

func (h *Handler) handleBanner(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/v1/banner/")
	if path == r.URL.Path {
		path = strings.TrimPrefix(r.URL.Path, "/api/v1/banner-images/")
	}
	parts := strings.Split(path, "/")
	if len(parts) == 0 || parts[0] == "" {
		writeJSON(w, map[string]any{"code": 404, "message": "not found"})
		return
	}

	// FINDING-023a 修复：banner 增删改（home/category/background/user-profile 的
	// POST/PUT/DELETE）全部是管理操作，需 admin；此前未认证者可任意替换/删除全站 banner。
	if r.Method != "GET" && r.Method != "OPTIONS" {
		if _, ok := httputil.RequireAdmin(w, r); !ok {
			return
		}
	}

	switch parts[0] {
	case "home":
		h.handleBannerHome(w, r, parts)
	case "category":
		h.handleBannerCategory(w, r, parts)
	case "background":
		h.handleBannerSingle(w, r, 3)
	case "user-profile":
		h.handleBannerUserProfiles(w, r, parts)
	case "upload":
		if r.Method == "POST" {
			// FINDING-023 修复：轮播图上传是管理操作，需 admin（此前未认证者可传任意图）。
			if _, ok := httputil.RequireAdmin(w, r); !ok {
				return
			}
			if err := r.ParseMultipartForm(32 << 20); err != nil { //nolint:gosec // G120: 已显式限制 32MB
				writeJSON(w, map[string]any{"code": 400, "message": "parse form: " + err.Error()})
				return
			}
			file, header, err := r.FormFile("file")
			if err != nil {
				writeJSON(w, map[string]any{"code": 400, "message": "file required"})
				return
			}
			dir := "/tmp/mybilibili-uploads/images"
			_ = os.MkdirAll(dir, 0o750)
			ext := filepath.Ext(header.Filename)
			if ext == "" {
				ext = ".jpg"
			}
			// 扩展名白名单：只允许图片类型，避免 .php/.sh 等可执行后缀落盘
			switch strings.ToLower(ext) {
			case ".jpg", ".jpeg", ".png", ".gif", ".webp":
			default:
				writeJSON(w, map[string]any{"code": 400, "message": "unsupported image type"})
				return
			}
			name := time.Now().Format("20060102150405") + "_" + strconv.FormatInt(time.Now().UnixNano(), 36) + ext
			dst := filepath.Join(dir, name)
			f, err := os.Create(dst) //nolint:gosec // G703: ext 已白名单校验,文件名由时间戳生成
			if err != nil {
				writeJSON(w, map[string]any{"code": 500, "message": "create file: " + err.Error()})
				return
			}
			io.Copy(f, file)
			_ = f.Close()
			defer file.Close() //nolint:errcheck // 上传文件句柄
			_, _ = imageutil.CompressAndReplace(dst)

			// 双写 MinIO（与 /uploads/ 反代路由对齐）。storage 未配置或写入失败时降级为本地，
			// 不阻塞 banner 上传；前端 imageUrl 仍是 /uploads/images/<name>，访问时由 core-service 反代到 MinIO。
			if h.storage != nil {
				key := "images/" + filepath.Base(dst)
				if rdr, oerr := os.Open(dst); oerr == nil { //nolint:gosec // G703: dst 由时间戳+白名单 ext 构成
					ct := "image/webp"
					switch strings.ToLower(ext) {
					case ".jpg", ".jpeg":
						ct = "image/jpeg"
					case ".png":
						ct = "image/png"
					case ".gif":
						ct = "image/gif"
					}
					if perr := h.storage.Put(r.Context(), "mybilibili", key, rdr, ct); perr != nil {
						log.Printf("WARN: minio put %s failed: %v (fallback to local)", key, perr)
					}
					rdr.Close()
				}
			}

			writeJSON(w, map[string]string{"url": "/uploads/images/" + filepath.Base(dst)})
			return
		}
		writeJSON(w, map[string]any{"code": 405, "message": "method not allowed"})
	default:
		writeJSON(w, map[string]any{"code": 404, "message": "not found"})
	}
}

func (h *Handler) handleBannerImages(w http.ResponseWriter, r *http.Request) {
	h.handleBanner(w, r)
}

// bannersFor 统一读取轮播/背景图；带 ?history=1 时返回含已归档（status=-1）的历史记录。
func (h *Handler) bannersFor(r *http.Request, bannerType int32, categoryID int64) []*BannerImage {
	var (
		list []*BannerImage
		err  error
	)
	if r.URL.Query().Get("history") == "1" {
		list, err = h.svc.ListBannersHistory(r.Context(), bannerType, categoryID)
	} else if categoryID > 0 {
		list, err = h.svc.ListBannersByCategory(r.Context(), bannerType, categoryID)
	} else {
		list, err = h.svc.ListBanners(r.Context(), bannerType)
	}
	if err != nil || list == nil {
		return []*BannerImage{}
	}
	return list
}

func (h *Handler) handleBannerHome(w http.ResponseWriter, r *http.Request, parts []string) {
	switch {
	case r.Method == "GET":
		writeJSON(w, h.bannersFor(r, 1, 0))
	case r.Method == "POST":
		b, err := decodeBanner(r)
		if err != nil {
			writeJSON(w, map[string]any{"code": 400, "message": "invalid body"})
			return
		}
		b.Type = 1
		_ = h.svc.CreateBanner(r.Context(), b)
		writeJSON(w, map[string]any{"status": "ok"})
	case r.Method == "PUT" && len(parts) >= 2:
		id, _ := strconv.ParseInt(parts[1], 10, 64)
		b, err := decodeBanner(r)
		if err != nil {
			writeJSON(w, map[string]any{"code": 400, "message": "invalid body"})
			return
		}
		b.Type = 1
		_ = h.svc.UpdateBanner(r.Context(), id, b)
		writeJSON(w, map[string]any{"status": "ok"})
	case r.Method == "DELETE" && len(parts) >= 2:
		id, _ := strconv.ParseInt(parts[1], 10, 64)
		_ = h.svc.DeleteBanner(r.Context(), id)
		writeJSON(w, map[string]any{"status": "ok"})
	default:
		writeJSON(w, map[string]any{"code": 405, "message": "method not allowed"})
	}
}

func (h *Handler) handleBannerCategory(w http.ResponseWriter, r *http.Request, parts []string) {
	categoryID, _ := strconv.ParseInt(parts[1], 10, 64)
	switch {
	case r.Method == "GET":
		writeJSON(w, h.bannersFor(r, 2, categoryID))
	case r.Method == "POST":
		b, err := decodeBanner(r)
		if err != nil {
			writeJSON(w, map[string]any{"code": 400, "message": "invalid body"})
			return
		}
		b.Type = 2
		b.CategoryID = categoryID
		_ = h.svc.CreateBanner(r.Context(), b)
		writeJSON(w, map[string]any{"status": "ok"})
	case r.Method == "PUT" && len(parts) >= 3:
		id, _ := strconv.ParseInt(parts[2], 10, 64)
		b, err := decodeBanner(r)
		if err != nil {
			writeJSON(w, map[string]any{"code": 400, "message": "invalid body"})
			return
		}
		b.Type = 2
		b.CategoryID = categoryID
		_ = h.svc.UpdateBanner(r.Context(), id, b)
		writeJSON(w, map[string]any{"status": "ok"})
	case r.Method == "DELETE" && len(parts) >= 3:
		id, _ := strconv.ParseInt(parts[2], 10, 64)
		_ = h.svc.DeleteBanner(r.Context(), id)
		writeJSON(w, map[string]any{"status": "ok"})
	default:
		writeJSON(w, map[string]any{"code": 405, "message": "method not allowed"})
	}
}

func (h *Handler) handleBannerUserProfiles(w http.ResponseWriter, r *http.Request, parts []string) {
	switch r.Method {
	case "GET":
		writeJSON(w, h.bannersFor(r, 4, 0))
	case "POST":
		b, err := decodeBanner(r)
		if err != nil {
			writeJSON(w, map[string]any{"code": 400, "message": "invalid body"})
			return
		}
		b.Type = 4
		_ = h.svc.CreateBanner(r.Context(), b)
		writeJSON(w, map[string]any{"status": "ok"})
	case "DELETE":
		// DELETE /banner/user-profile/{id} - 删除单个
		// DELETE /banner/user-profile     - 删除全部
		if len(parts) >= 2 && parts[1] != "" {
			id, _ := strconv.ParseInt(parts[1], 10, 64)
			_ = h.svc.DeleteBanner(r.Context(), id)
		} else {
			list, _ := h.svc.ListBanners(r.Context(), 4)
			for _, b := range list {
				_ = h.svc.DeleteBanner(r.Context(), b.ID)
			}
		}
		writeJSON(w, map[string]any{"status": "ok"})
	default:
		writeJSON(w, map[string]any{"code": 405, "message": "method not allowed"})
	}
}

func (h *Handler) handleBannerSingle(w http.ResponseWriter, r *http.Request, bannerType int32) {
	switch r.Method {
	case "GET":
		// type=3 (background) 返回列表：支持 morning/afternoon/evening 三时段图；
		// type=4 (user-profile) 返回列表：支持多张用户主页背景图供切换。
		writeJSON(w, h.bannersFor(r, bannerType, 0))
	case "POST":
		b, err := decodeBanner(r)
		if err != nil {
			writeJSON(w, map[string]any{"code": 400, "message": "invalid body"})
			return
		}
		b.Type = bannerType
		_ = h.svc.CreateBanner(r.Context(), b)
		writeJSON(w, map[string]any{"status": "ok"})
	case "DELETE":
		list, _ := h.svc.ListBanners(r.Context(), bannerType)
		for _, b := range list {
			_ = h.svc.DeleteBanner(r.Context(), b.ID)
		}
		writeJSON(w, map[string]any{"status": "ok"})
	default:
		writeJSON(w, map[string]any{"code": 405, "message": "method not allowed"})
	}
}

func decodeBanner(r *http.Request) (*BannerImage, error) {
	var req struct {
		Title     string `json:"title"`
		ImageURL  string `json:"image_url"`
		LinkURL   string `json:"link_url"`
		SortOrder int32  `json:"sort_order"`
		Status    int32  `json:"status"`
		TimeSlot  string `json:"time_slot"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		// FINDING-061 修复：畸形 body 不再静默成功（此前 decode 错被吞）。
		return nil, err
	}
	if req.Status == 0 {
		req.Status = 1
	}
	if req.TimeSlot == "" {
		req.TimeSlot = "default"
	}
	return &BannerImage{Title: req.Title, ImageURL: req.ImageURL, LinkURL: req.LinkURL, SortOrder: req.SortOrder, Status: req.Status, TimeSlot: req.TimeSlot}, nil
}

func (h *Handler) handleStatistics(w http.ResponseWriter, r *http.Request) {
	stats, _ := h.svc.Statistics(r.Context())
	writeJSON(w, stats)
}

func (h *Handler) handleStatisticsByPath(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/v1/statistics/")
	switch path {
	case "overview":
		stats, _ := h.svc.Statistics(r.Context())
		writeJSON(w, stats)
	case "manuscript/status":
		data := map[string]interface{}{}
		h.svc.repo.db.QueryRowContext(r.Context(),
			`SELECT COUNT(*) FILTER (WHERE review_status=0), COUNT(*) FILTER (WHERE review_status=1),
			        COUNT(*) FILTER (WHERE status=3), COUNT(*) FILTER (WHERE status=4)
			 FROM manuscripts`).Scan(
			func() *int64 { var v int64; data["pending_review"] = &v; return &v }(),
			func() *int64 { var v int64; data["approved"] = &v; return &v }(),
			func() *int64 { var v int64; data["published"] = &v; return &v }(),
			func() *int64 { var v int64; data["rejected"] = &v; return &v }())
		writeJSON(w, data)
	case "manuscript/recent":
		limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
		if limit < 1 || limit > 50 {
			limit = 10
		}
		rows, err := h.svc.repo.db.QueryContext(r.Context(),
			`SELECT id, user_id, title, cover_url, view_count, upload_time
			 FROM manuscripts ORDER BY COALESCE(upload_time, to_timestamp(0)) DESC LIMIT $1`, limit)
		if err != nil {
			writeJSON(w, []interface{}{})
			return
		}
		defer rows.Close()
		list := []map[string]interface{}{}
		for rows.Next() {
			var id, uid, views int64
			var title string
			var cover sql.NullString
			var uploaded sql.NullTime
			if err := rows.Scan(&id, &uid, &title, &cover, &views, &uploaded); err != nil {
				writeJSON(w, []interface{}{})
				return
			}
			item := map[string]interface{}{
				"id": id, "user_id": uid, "title": title,
				"cover_url": cover.String, "view_count": views,
			}
			if uploaded.Valid {
				item["created_at"] = uploaded.Time.Format(time.RFC3339)
			}
			list = append(list, item)
		}
		writeJSON(w, list)
	default:
		writeJSON(w, map[string]interface{}{})
	}
}
