package manuscript

import (
	"context"
	"crypto/md5" //nolint:gosec // G501: md5 仅用于生成 uploadID 去重,非安全用途
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"mybilibili/core/internal/comment"
	"mybilibili/core/internal/social"
	"mybilibili/core/internal/user"
	"mybilibili/pkg/errors"
	"mybilibili/pkg/httputil"
	"mybilibili/pkg/imageutil"
	pb "mybilibili/pkg/pb"
)

type CommentService = comment.CommentService
type InteractionService = social.InteractionService

// ManuscriptHTTPHandler 提供稿件域的 HTTP JSON 端点（Flutter App 与 web-ts 直接消费），
// 覆盖公开稿件列表/详情、互动、以及上传会话等内部兜底路由。
// 全部走单一 /api/v1/manuscript/ 子树分发，避免 ServeMux 通配符 pattern 互相冲突。
type ManuscriptHTTPHandler struct {
	db             *sql.DB
	manuscriptSvc  *ManuscriptService
	commentSvc     *CommentService
	interactionSvc *InteractionService
}

func NewManuscriptHTTPHandler(db *sql.DB, manuscriptSvc *ManuscriptService, commentSvc *CommentService, interactionSvc *InteractionService) *ManuscriptHTTPHandler {
	return &ManuscriptHTTPHandler{
		db:             db,
		manuscriptSvc:  manuscriptSvc,
		commentSvc:     commentSvc,
		interactionSvc: interactionSvc,
	}
}

func (h *ManuscriptHTTPHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("/api/v1/manuscript/", h.handleRouter)
}

// handleRouter 手动分派 /api/v1/manuscript/ 下的所有子路径。
func (h *ManuscriptHTTPHandler) handleRouter(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/v1/manuscript/")
	if path == "" {
		http.Error(w, "not found", 404)
		return
	}
	h.handleManuscriptRoute(w, r, strings.Split(path, "/"))
}

func (h *ManuscriptHTTPHandler) handleManuscriptRoute(w http.ResponseWriter, r *http.Request, parts []string) {
	switch manuscriptRouteName(parts) {
	case "uploadSession":
		h.handleUploadSession(w, r)
	case "uploadSessionByID":
		h.handleUploadSessionByID(w, r)
	case "uploadSessionComplete":
		r.SetPathValue("id", parts[1])
		h.handleUploadComplete(w, r)
	case "uploadChunk":
		h.handleUploadChunk(w, r)
	case "uploadCompleteWeb":
		h.handleUploadCompleteWeb(w, r)
	case "fixDurations":
		h.handleFixDurations(w, r)
	case "internal":
		h.handleInternalByPath(w, r)
	case "recommended":
		h.handleRecommended(w, r)
	case "hot":
		h.handleHot(w, r)
	case "list", "meList":
		h.handleManuscriptList(w, r)
	case "meStats":
		h.handleMyManuscriptStats(w, r)
	case "meSubtitles":
		h.handleMySubtitles(w, r)
	case "category":
		r.SetPathValue("id", parts[1])
		h.handleCategory(w, r)
	case "userSearch":
		r.SetPathValue("id", parts[1])
		h.handleUserSearch(w, r)
	case "userStats":
		r.SetPathValue("id", parts[1])
		h.handleUserManuscriptStats(w, r)
	case "userManuscripts":
		r.SetPathValue("id", parts[1])
		h.handleUserManuscripts(w, r)
	case "userCollections":
		h.handleMyCollections(w, r)
	case "userCoins":
		h.handleMyCoins(w, r)
	case "userLikes":
		h.handleMyLikes(w, r)
	case "favoriteFolders":
		h.handleFavoriteFolders(w, r)
	case "favoriteFolderByID":
		r.SetPathValue("id", parts[2])
		h.handleFavoriteFolderByID(w, r)
	case "favoriteFolderVideos":
		r.SetPathValue("id", parts[2])
		h.handleFavoriteFolderVideos(w, r)
	case "detail":
		// 兼容两种 URL：/manuscript/{id}（旧）和 /manuscript/detail/{id}（新）
		if len(parts) == 1 {
			r.SetPathValue("id", parts[0])
		} else {
			r.SetPathValue("id", parts[1])
		}
		// 单段 /manuscript/{id} 上按 method 分派：GET 详情 / PUT 更新 / DELETE 删除。
		// （此前这里无条件进 detail，导致编辑与删除请求被详情吞掉）
		switch r.Method {
		case http.MethodPut:
			h.handleUpdateManuscript(w, r)
		case http.MethodDelete:
			h.handleDeleteManuscript(w, r)
		default:
			h.handleManuscriptDetail(w, r)
		}
	case "updateManuscript":
		r.SetPathValue("id", parts[0])
		h.handleUpdateManuscript(w, r)
	case "deleteManuscript":
		r.SetPathValue("id", parts[0])
		h.handleDeleteManuscript(w, r)
	case "publishManuscript":
		r.SetPathValue("id", parts[0])
		h.handlePublishManuscript(w, r)
	case "unpublishManuscript":
		r.SetPathValue("id", parts[0])
		h.handleUnpublishManuscript(w, r)
	case "status":
		r.SetPathValue("id", parts[0])
		h.handleInteractionStatus(w, r)
	case "like":
		r.SetPathValue("id", parts[0])
		h.handleLike(w, r)
	case "coin":
		r.SetPathValue("id", parts[0])
		h.handleCoin(w, r)
	case "collect":
		r.SetPathValue("id", parts[0])
		h.handleCollect(w, r)
	case "videoFavorite":
		r.SetPathValue("id", parts[0])
		h.handleVideoFavorite(w, r)
	case "videoFavoriteFolders":
		r.SetPathValue("id", parts[0])
		h.handleVideoFavoriteFolders(w, r)
	case "videoFavoriteFolderByID":
		r.SetPathValue("id", parts[0])
		r.SetPathValue("folderId", parts[3])
		h.handleVideoFavoriteFolderByID(w, r)
	case "share":
		r.SetPathValue("id", parts[0])
		h.handleShare(w, r)
	case "commentCount":
		r.SetPathValue("id", parts[0])
		h.handleCommentCount(w, r)
	case "incrementComment":
		r.SetPathValue("id", parts[0])
		h.handleIncrementComment(w, r)
	case "decrementComment":
		r.SetPathValue("id", parts[0])
		h.handleDecrementComment(w, r)
	default:
		http.Error(w, "not found", 404)
	}
}

// manuscriptRouteName 将 /api/v1/manuscript/ 前缀后的路径段映射为路由名。
func manuscriptRouteName(parts []string) string {
	if len(parts) == 0 {
		return ""
	}
	switch parts[0] {
	case "upload-session":
		switch len(parts) {
		case 1:
			return "uploadSession"
		case 2:
			return "uploadSessionByID"
		case 3:
			if parts[2] == "complete" {
				return "uploadSessionComplete"
			}
		}
		return ""
	case "upload-chunk":
		if len(parts) == 1 {
			return "uploadChunk"
		}
		return ""
	case "upload-complete":
		if len(parts) == 1 {
			return "uploadCompleteWeb"
		}
		return ""
	case "fix-durations":
		if len(parts) == 1 {
			return "fixDurations"
		}
		return ""
	case "internal":
		return "internal"
	case "recommended":
		if len(parts) == 1 {
			return "recommended"
		}
		return ""
	case "hot":
		if len(parts) == 1 {
			return "hot"
		}
		return ""
	case "list":
		if len(parts) == 1 {
			return "list"
		}
		return ""
	case "detail":
		if len(parts) == 1 || len(parts) == 2 {
			return "detail"
		}
		return ""
	case "me":
		if len(parts) == 2 && parts[1] == "list" {
			return "meList"
		}
		if len(parts) == 2 && parts[1] == "stats" {
			return "meStats"
		}
		if len(parts) == 2 && parts[1] == "subtitles" {
			return "meSubtitles"
		}
		return ""
	case "category":
		if len(parts) == 2 {
			return "category"
		}
		return ""
	case "user":
		if len(parts) == 3 && parts[2] == "search" {
			return "userSearch"
		}
		if len(parts) == 3 && parts[2] == "stats" {
			return "userStats"
		}
		if len(parts) == 2 && parts[1] == "collections" {
			return "userCollections"
		}
		if len(parts) == 2 && parts[1] == "likes" {
			return "userLikes"
		}
		if len(parts) == 2 && parts[1] == "coins" {
			return "userCoins"
		}
		if len(parts) == 2 {
			return "userManuscripts"
		}
		return ""
	case "favorite":
		if len(parts) == 2 && parts[1] == "folders" {
			return "favoriteFolders"
		}
		if len(parts) == 3 && parts[1] == "folders" {
			return "favoriteFolderByID"
		}
		if len(parts) == 4 && parts[1] == "folders" && parts[3] == "videos" {
			return "favoriteFolderVideos"
		}
		return ""
	default:
		switch len(parts) {
		case 1:
			return "detail"
		case 2:
			switch parts[1] {
			case "status":
				return "status"
			case "like":
				return "like"
			case "coin":
				return "coin"
			case "collect":
				return "collect"
			case "share":
				return "share"
			case "favorite":
				return "videoFavorite"
			case "comment-count":
				return "commentCount"
			case "increment-comment":
				return "incrementComment"
			case "decrement-comment":
				return "decrementComment"
			case "publish":
				return "publishManuscript"
			case "unpublish":
				return "unpublishManuscript"
			}
		case 3:
			if parts[1] == "favorite" && parts[2] == "folders" {
				return "videoFavoriteFolders"
			}
		case 4:
			if parts[1] == "favorite" && parts[2] == "folders" {
				return "videoFavoriteFolderByID"
			}
		}
		return ""
	}
}

// ---- 上传会话与内部兜底 ----

// categoryExists 校验分区 id 是否真实存在于 categories 表。
func (h *ManuscriptHTTPHandler) categoryExists(ctx context.Context, id int64) (bool, error) {
	var exists bool
	err := h.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM categories WHERE id = $1)`, id).Scan(&exists)
	return exists, err
}

// requireCategory 校验分区必填且存在，否则返回 false（已写出错误响应）。
func (h *ManuscriptHTTPHandler) requireCategory(ctx context.Context, w http.ResponseWriter, id int64) bool {
	if id <= 0 {
		httputil.WriteJSON(w, http.StatusBadRequest, map[string]interface{}{"code": 400, "message": "请选择稿件分区", "data": nil})
		return false
	}
	exists, err := h.categoryExists(ctx, id)
	if err != nil || !exists {
		httputil.WriteJSON(w, http.StatusBadRequest, map[string]interface{}{"code": 400, "message": "分区不存在", "data": nil})
		return false
	}
	return true
}

func (h *ManuscriptHTTPHandler) handleUploadSession(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "method not allowed", 405)
		return
	}
	userID := httputil.GetUserIDFromHeader(r)
	if userID == 0 {
		http.Error(w, "unauthorized", 401)
		return
	}
	var req struct {
		ClientID    string           `json:"client_id"`
		Title       string           `json:"title"`
		Description string           `json:"description"`
		CategoryID  int64            `json:"category_id"`
		Tags        []string         `json:"tags"`
		Videos      []map[string]any `json:"videos"`
		TotalChunks *int             `json:"total_chunks"`
	}
	json.NewDecoder(r.Body).Decode(&req)
	if req.ClientID == "" && req.Title == "" && req.CategoryID == 0 && req.TotalChunks == nil {
		http.Error(w, "invalid upload session request", 400)
		return
	}
	var uploadID string
	if req.ClientID != "" {
		uploadID = req.ClientID
	} else {
		sum := md5.Sum([]byte(fmt.Sprintf("%d-%d-%s", userID, req.CategoryID, req.Title))) //nolint:gosec // G401: 非安全用途
		uploadID = hex.EncodeToString(sum[:])
	}
	total := 0
	if req.TotalChunks != nil {
		total = *req.TotalChunks
	}
	for _, v := range req.Videos {
		if tc, ok := v["total_chunks"].(float64); ok {
			total += int(tc)
		}
	}
	tags, _ := json.Marshal(req.Tags)
	videos, _ := json.Marshal(req.Videos)
	if req.CategoryID != 0 {
		exists, err := h.categoryExists(r.Context(), req.CategoryID)
		if err != nil || !exists {
			httputil.WriteJSON(w, http.StatusBadRequest, map[string]interface{}{"code": 400, "message": "分区不存在", "data": nil})
			return
		}
	}
	_, err := h.db.ExecContext(r.Context(),
		`INSERT INTO upload_sessions (id, user_id, title, description, category_id, tags, videos, total_chunks, status)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,'pending')
		 ON CONFLICT (id) DO UPDATE SET
		   title=EXCLUDED.title,
		   description=EXCLUDED.description,
		   category_id=EXCLUDED.category_id,
		   tags=EXCLUDED.tags,
		   videos=EXCLUDED.videos,
		   total_chunks=EXCLUDED.total_chunks,
		   updated_at=NOW()`,
		uploadID, userID, req.Title, req.Description, req.CategoryID, string(tags), string(videos), total)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	json.NewEncoder(w).Encode(map[string]interface{}{"upload_id": uploadID, "status": "pending", "total_chunks": total})
}

func (h *ManuscriptHTTPHandler) handleUploadSessionByID(w http.ResponseWriter, r *http.Request) {
	uploadID := strings.TrimPrefix(r.URL.Path, "/api/v1/manuscript/upload-session/")
	if uploadID == "" {
		http.Error(w, "not found", 404)
		return
	}
	userID := httputil.GetUserIDFromHeader(r)
	switch r.Method {
	case "GET":
		row := h.db.QueryRowContext(r.Context(),
			`SELECT id, user_id, title, COALESCE(category_id,0), uploaded_chunks, total_chunks, status
			 FROM upload_sessions WHERE id = $1 AND user_id = $2`, uploadID, userID)
		var id string
		var uid int64
		var title string
		var catID int64
		var uploaded, total int
		var status string
		if err := row.Scan(&id, &uid, &title, &catID, &uploaded, &total, &status); err != nil {
			http.Error(w, "not found", 404)
			return
		}
		json.NewEncoder(w).Encode(map[string]interface{}{
			"upload_id": id, "user_id": uid, "title": title, "category_id": catID,
			"uploaded_chunks": uploaded, "total_chunks": total, "status": status,
		})
	case "DELETE":
		_, err := h.db.ExecContext(r.Context(), `DELETE FROM upload_sessions WHERE id = $1 AND user_id = $2`, uploadID, userID)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		w.Write([]byte(`{"status":"ok"}`))
	default:
		http.Error(w, "method not allowed", 405)
	}
}

// handleUploadComplete 从会话创建稿件与视频（URL 导入）。
func (h *ManuscriptHTTPHandler) handleUploadComplete(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		httputil.WriteJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"code": 405, "message": "method not allowed", "data": nil})
		return
	}
	uid, ok := httputil.RequireUser(w, r)
	if !ok {
		return
	}
	uploadID := httputil.PathValue(r, "id")
	var owner int64
	if err := h.db.QueryRowContext(r.Context(), `SELECT user_id FROM upload_sessions WHERE id=$1`, uploadID).Scan(&owner); err != nil {
		errors.WriteHTTPError(w, errors.ErrNotFound("upload session not found"))
		return
	}
	if owner != uid {
		errors.WriteHTTPError(w, errors.ErrPermissionDenied("forbidden"))
		return
	}
	var title, desc, tags, videos string
	var catID sql.NullInt64
	if err := h.db.QueryRowContext(r.Context(),
		`SELECT title, description, category_id, tags, videos
		 FROM upload_sessions WHERE id = $1`, uploadID).Scan(&title, &desc, &catID, &tags, &videos); err != nil {
		errors.WriteHTTPError(w, errors.ErrInternal("load upload session failed"))
		return
	}

	playURL := ""
	var vv []map[string]interface{}
	_ = json.Unmarshal([]byte(videos), &vv)
	if len(vv) > 0 {
		if u, ok := vv[0]["url"].(string); ok {
			playURL = u
		}
		// FINDING-021 修复：空/缺失 video_url 不覆盖有效 url（此前误报无播放源）。
		if u, ok := vv[0]["video_url"].(string); ok && u != "" {
			playURL = u
		}
	}
	if playURL == "" {
		errors.WriteHTTPError(w, errors.ErrInvalidArgument("no playable video source"))
		return
	}

	categoryID := int64(0)
	if catID.Valid {
		categoryID = catID.Int64
	}
	if !h.requireCategory(r.Context(), w, categoryID) {
		return
	}
	// FINDING-058 修复：稿件+视频+标签+upload_session 状态包进同一事务——
	// 视频插入失败则稿件回滚，不产生孤儿稿件（此前独立 autocommit，视频失败仍持久稿件）。
	tx, err := h.db.BeginTx(r.Context(), nil)
	if err != nil {
		errors.WriteHTTPError(w, errors.ErrInternal("begin tx failed"))
		return
	}
	defer tx.Rollback() //nolint:errcheck // 提交成功后 return,回滚必失败
	var msID int64
	if err := tx.QueryRowContext(r.Context(),
		`INSERT INTO manuscripts (title, description, cover_url, user_id, category_id, status, review_status, upload_time, updated_at)
		 VALUES ($1,$2,'',$3,$4,0,0,NOW(),NOW()) RETURNING id`,
		title, desc, uid, categoryID).Scan(&msID); err != nil {
		errors.WriteHTTPError(w, errors.ErrInternal("create manuscript failed"))
		return
	}
	var vid int64
	if err := tx.QueryRowContext(r.Context(),
		`INSERT INTO videos (manuscript_id, video_order, title, play_url_hd, source_video_url, process_status, upload_time, updated_at)
		 VALUES ($1,0,$2,$3,$3,0,NOW(),NOW()) RETURNING id`,
		msID, title, playURL).Scan(&vid); err != nil {
		errors.WriteHTTPError(w, errors.ErrInternal("create video failed"))
		return
	}
	var tagList []string
	if text := strings.TrimSpace(tags); text != "" {
		if strings.HasPrefix(text, "[") {
			_ = json.Unmarshal([]byte(text), &tagList)
		} else {
			for _, t := range strings.Split(text, ",") {
				t = strings.TrimSpace(t)
				if t != "" {
					tagList = append(tagList, t)
				}
			}
		}
	}
	for _, t := range tagList {
		var tid int64
		_ = tx.QueryRowContext(r.Context(),
			`INSERT INTO tags (name) VALUES ($1) ON CONFLICT (name) DO UPDATE SET name = EXCLUDED.name RETURNING id`, t).Scan(&tid)
		_, _ = tx.ExecContext(r.Context(),
			`INSERT INTO video_tags (video_id, tag_id) VALUES ($1,$2) ON CONFLICT DO NOTHING`, vid, tid)
	}
	_, _ = tx.ExecContext(r.Context(),
		`UPDATE upload_sessions SET status = 'uploaded', updated_at = NOW() WHERE id = $1`, uploadID)
	if err := tx.Commit(); err != nil {
		errors.WriteHTTPError(w, errors.ErrInternal("commit tx failed"))
		return
	}
	user.AwardExperience(r.Context(), h.db, uid, 10)
	httputil.WriteOK(w, map[string]interface{}{"manuscript_id": msID, "status": "uploaded"})
}

func (h *ManuscriptHTTPHandler) handleFixDurations(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "method not allowed", 405)
		return
	}
	_, _ = h.db.ExecContext(r.Context(),
		`UPDATE manuscripts m SET duration_seconds = COALESCE((
		   SELECT SUM(v.duration_seconds) FROM videos v WHERE v.manuscript_id = m.id
		 ), 0), updated_at = NOW()`)
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func (h *ManuscriptHTTPHandler) handleInternalByPath(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/v1/manuscript/internal/")
	parts := strings.Split(path, "/")
	if len(parts) >= 2 && parts[1] == "take-down" && r.Method == "PUT" {
		// FINDING-022 修复：下架稿件是管理操作，需 admin 身份（此前未认证者可下架任意稿件）。
		if _, ok := httputil.RequireAdmin(w, r); !ok {
			return
		}
		id, _ := strconv.ParseInt(parts[0], 10, 64)
		_, _ = h.db.ExecContext(r.Context(),
			`UPDATE manuscripts SET status = -1, review_status = 2, updated_at = NOW() WHERE id = $1`, id)
		w.Write([]byte(`{"status":"ok"}`))
		return
	}
	http.Error(w, "not found", 404)
}

func (h *ManuscriptHTTPHandler) handleCommentCount(w http.ResponseWriter, r *http.Request) {
	if r.Method != "PUT" {
		http.Error(w, "method not allowed", 405)
		return
	}
	// FINDING-022 修复：评论数篡改需 admin（comment 服务直接写 DB，不走此 HTTP 端点）。
	if _, ok := httputil.RequireAdmin(w, r); !ok {
		return
	}
	id, _ := strconv.ParseInt(httputil.PathValue(r, "id"), 10, 64)
	count, _ := strconv.ParseInt(r.URL.Query().Get("count"), 10, 64)
	_, _ = h.db.ExecContext(r.Context(), `UPDATE manuscripts SET comment_count = $2 WHERE id = $1`, id, count)
	w.Write([]byte(`{"status":"ok"}`))
}

func (h *ManuscriptHTTPHandler) handleIncrementComment(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "method not allowed", 405)
		return
	}
	// FINDING-022 修复：同上，需 admin。
	if _, ok := httputil.RequireAdmin(w, r); !ok {
		return
	}
	id, _ := strconv.ParseInt(httputil.PathValue(r, "id"), 10, 64)
	_, _ = h.db.ExecContext(r.Context(), `UPDATE manuscripts SET comment_count = comment_count + 1 WHERE id = $1`, id)
	w.Write([]byte(`{"status":"ok"}`))
}

func (h *ManuscriptHTTPHandler) handleDecrementComment(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "method not allowed", 405)
		return
	}
	// FINDING-022 修复：同上，需 admin。
	if _, ok := httputil.RequireAdmin(w, r); !ok {
		return
	}
	id, _ := strconv.ParseInt(httputil.PathValue(r, "id"), 10, 64)
	_, _ = h.db.ExecContext(r.Context(), `UPDATE manuscripts SET comment_count = GREATEST(comment_count - 1, 0) WHERE id = $1`, id)
	w.Write([]byte(`{"status":"ok"}`))
}

// ---- 公开稿件 ----

// manuscriptToMap 将 pb 稿件编码为 snake_case JSON map，
// 并给 uploader 补 nickname/username（Flutter 读取）。
func snakeToCamel(s string) string {
	parts := strings.Split(s, "_")
	for i := 1; i < len(parts); i++ {
		if len(parts[i]) > 0 {
			parts[i] = strings.ToUpper(parts[i][:1]) + parts[i][1:]
		}
	}
	return strings.Join(parts, "")
}

func convertKeysToCamel(v interface{}) interface{} {
	switch val := v.(type) {
	case map[string]interface{}:
		out := make(map[string]interface{}, len(val))
		for k, vv := range val {
			ck := snakeToCamel(k)
			out[ck] = convertKeysToCamel(vv)
		}
		return out
	case []interface{}:
		for i, e := range val {
			val[i] = convertKeysToCamel(e)
		}
		return val
	default:
		return v
	}
}

func manuscriptToMap(info *pb.ManuscriptInfo) map[string]interface{} {
	m := map[string]interface{}{
		"id": info.Id, "title": info.Title, "description": info.Description,
		"cover_url": info.CoverUrl, "user_id": info.UserId,
		"category_id": info.CategoryId, "category_name": info.CategoryName,
		"view_count": info.ViewCount, "like_count": info.LikeCount,
		"coin_count": info.CoinCount, "collect_count": info.CollectCount,
		"share_count": info.ShareCount, "comment_count": info.CommentCount,
		"danmaku_count": info.DanmakuCount,
		"duration":      info.Duration, "duration_seconds": info.DurationSeconds,
		"status": info.Status, "review_status": info.ReviewStatus,
		"review_reason": info.ReviewReason,
		"created_at":    info.CreatedAt, "updated_at": info.UpdatedAt,
		"first_video_id":       info.FirstVideoId,
		"first_video_play_url": info.FirstVideoPlayUrl,
		"is_vertical":          info.IsVertical,
		"source_type":          info.SourceType,
	}
	if info.Uploader != nil {
		m["uploader"] = map[string]interface{}{
			"id": info.Uploader.Id, "name": info.Uploader.Name,
			"avatar": info.Uploader.Avatar, "level": info.Uploader.Level,
			"bio": info.Uploader.Bio, "signature": info.Uploader.Signature,
			"follower_count":  info.Uploader.FollowerCount,
			"following_count": info.Uploader.FollowingCount,
			"liked_count":     info.Uploader.LikedCount,
			"following":       info.Uploader.Following,
		}
	}
	if info.Tags != nil {
		m["tags"] = info.Tags
	}
	if info.Videos != nil {
		videos := make([]map[string]interface{}, 0, len(info.Videos))
		for _, v := range info.Videos {
			videos = append(videos, map[string]interface{}{
				"id": v.Id, "title": v.Title, "description": v.Description,
				"playUrl": v.PlayUrl, "playUrlHd": v.PlayUrlHd,
				"playUrlSd": v.PlayUrlSd, "playUrlLd": v.PlayUrlLd,
				"duration": v.Duration, "durationSeconds": v.DurationSeconds,
				"videoOrder": v.VideoOrder, "status": v.Status,
				"processStatus":   v.ProcessStatus,
				"processProgress": v.ProcessProgress,
				"processStage":    v.ProcessStage, "processError": v.ProcessError,
				"isVertical": v.IsVertical,
			})
		}
		m["videos"] = videos
	}
	m = convertKeysToCamel(m).(map[string]interface{})
	if up, ok := m["uploader"].(map[string]interface{}); ok {
		if name, ok := up["name"].(string); ok {
			up["nickname"] = name
			up["username"] = name
		}
	}
	return m
}

func manuscriptListToJSON(infos []*pb.ManuscriptInfo) []map[string]interface{} {
	out := make([]map[string]interface{}, 0, len(infos))
	for _, info := range infos {
		out = append(out, manuscriptToMap(info))
	}
	return out
}

// handleRecommended 返回首页推荐稿件列表（公开稿件，按热度+新鲜度排序）。
//
// @Summary      推荐稿件列表
// @Description  首页轮播/推荐位的稿件流，refresh_time 递增可获得不同顺序
// @Tags         manuscript
// @Produce      json
// @Param        refresh_time  query     int  false  "随机种子（递增以换一换）"
// @Success      200           {object}  string  "Manuscript list"
// @Router       /manuscript/recommended [get]
func (h *ManuscriptHTTPHandler) handleRecommended(w http.ResponseWriter, r *http.Request) {
	uid := httputil.GetUserIDFromHeader(r)
	// 从 query 读 refresh_time，作为随机种子（每次换一换递增，让推荐顺序真正变化）
	var refreshTime int64 = 0
	if v := r.URL.Query().Get("refresh_time"); v != "" {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil && n >= 0 {
			refreshTime = n
		}
	}
	// 映射到 PG setseed 合法范围 (-1, 1)
	seed := float64(refreshTime%10000)/10000.0*2.0 - 1.0
	resp, err := h.manuscriptSvc.ListRecommended(r.Context(), &pb.ListRecommendedRequest{UserId: uid}, seed)
	if err != nil {
		errors.WriteHTTPError(w, err)
		return
	}
	httputil.WriteOK(w, manuscriptListToJSON(resp.Manuscripts))
}

// handleHot 返回热门稿件列表（首页热门区）。
//
// @Summary      热门稿件列表
// @Description  按热度排序的稿件流，分页参数 page/page_size
// @Tags         manuscript
// @Produce      json
// @Param        page       query     int  false  "页码（默认 1）"
// @Param        page_size  query     int  false  "每页条数（默认 30）"
// @Success      200        {object}  string  "Hot manuscript list"
// @Router       /manuscript/hot [get]
func (h *ManuscriptHTTPHandler) handleHot(w http.ResponseWriter, r *http.Request) {
	uid := httputil.GetUserIDFromHeader(r)
	// seed + offset：seed 决定乱序排列，offset 实现分页
	var seed float64 = 0
	var offset int32 = 0
	if v := r.URL.Query().Get("seed"); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			// setseed 合法范围 (-1, 1)，clamp 一下
			if f > 1 {
				f = f - float64(int64(f))
			}
			if f < -1 {
				f = f + float64(int64(-f))
			}
			seed = f
		}
	}
	if v := r.URL.Query().Get("offset"); v != "" {
		if n, err := strconv.ParseInt(v, 10, 32); err == nil && n >= 0 {
			offset = int32(n)
		}
	}
	resp, err := h.manuscriptSvc.ListHot(r.Context(), &pb.ListHotRequest{UserId: uid}, seed, offset)
	if err != nil {
		errors.WriteHTTPError(w, err)
		return
	}
	httputil.WriteOK(w, manuscriptListToJSON(resp.Manuscripts))
}

// handleManuscriptDetail 稿件详情：按稿件 id 取，未命中时按视频 id 兜底（兼容旧版 teriteri）。
//
// @Summary      稿件详情
// @Description  按路径参数 id 取稿件详情，未命中则按 video id 兜底（兼容 teriteri 旧版 URL）
// @Tags         manuscript
// @Produce      json
// @Param        id  path      int  true  "稿件 id 或视频 id"
// @Success      200 {object}  string  "Manuscript detail"
// @Failure      400 {string}  string  "invalid manuscript id"
// @Failure      404 {string}  string  "稿件不存在"
// @Router       /manuscript/detail/{id} [get]
func (h *ManuscriptHTTPHandler) handleManuscriptDetail(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(httputil.PathValue(r, "id"), 10, 64)
	if id <= 0 {
		httputil.WriteJSON(w, http.StatusBadRequest, map[string]interface{}{"code": 400, "message": "invalid manuscript id", "data": nil})
		return
	}
	// 兼容旧版 teriteri URL 中的 video id：先按 manuscript id 查，未命中则按 video id 兜底查。
	var msID int64
	if err := h.db.QueryRowContext(r.Context(), `SELECT id FROM manuscripts WHERE id = $1`, id).Scan(&msID); err != nil {
		if err == sql.ErrNoRows {
			if err := h.db.QueryRowContext(r.Context(), `SELECT manuscript_id FROM videos WHERE id = $1`, id).Scan(&msID); err != nil {
				errors.WriteHTTPError(w, errors.ErrNotFound("manuscript not found"))
				return
			}
		} else {
			errors.WriteHTTPError(w, errors.ErrInternal("database error"))
			return
		}
	}
	uid := httputil.GetUserIDFromHeader(r)
	resp, err := h.manuscriptSvc.GetManuscriptWithVideos(r.Context(), &pb.GetManuscriptWithVideosRequest{Id: msID, CurrentUserId: uid})
	if err != nil {
		errors.WriteHTTPError(w, err)
		return
	}
	httputil.WriteOK(w, manuscriptToMap(resp.Manuscript))
}

func (h *ManuscriptHTTPHandler) handleCategory(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(httputil.PathValue(r, "id"), 10, 64)
	page, size := httputil.ParsePageParams(r)
	resp, err := h.manuscriptSvc.ListByCategory(r.Context(), &pb.ListByCategoryRequest{CategoryId: id, Page: page, PageSize: size})
	if err != nil {
		errors.WriteHTTPError(w, err)
		return
	}
	httputil.WriteOK(w, manuscriptListToJSON(resp.Manuscripts))
}

func (h *ManuscriptHTTPHandler) handleUserManuscripts(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(httputil.PathValue(r, "id"), 10, 64)
	status := convertManuscriptStatusParam(r.URL.Query().Get("status"))
	page, size := httputil.ParsePageParams(r)
	resp, err := h.manuscriptSvc.ListUserManuscripts(r.Context(), &pb.ListUserManuscriptsRequest{
		UserId: id, Status: status, Page: page, PageSize: size,
	})
	if err != nil {
		errors.WriteHTTPError(w, err)
		return
	}
	httputil.WriteOK(w, manuscriptListPageJSON(resp))
}

func (h *ManuscriptHTTPHandler) handleUserSearch(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(httputil.PathValue(r, "id"), 10, 64)
	keyword := r.URL.Query().Get("keyword")
	sort := r.URL.Query().Get("sort")
	resp, err := h.manuscriptSvc.SearchUserManuscripts(r.Context(), &pb.SearchUserManuscriptsRequest{UserId: id, Keyword: keyword, Sort: sort})
	if err != nil {
		errors.WriteHTTPError(w, err)
		return
	}
	httputil.WriteOK(w, manuscriptListToJSON(resp.Manuscripts))
}

func (h *ManuscriptHTTPHandler) handleManuscriptList(w http.ResponseWriter, r *http.Request) {
	uid, ok := httputil.RequireUser(w, r)
	if !ok {
		return
	}
	status := convertManuscriptStatusParam(r.URL.Query().Get("status"))
	page, size := httputil.ParsePageParams(r)
	resp, err := h.manuscriptSvc.ListUserManuscripts(r.Context(), &pb.ListUserManuscriptsRequest{
		UserId: uid, Status: status, Page: page, PageSize: size,
	})
	if err != nil {
		errors.WriteHTTPError(w, err)
		return
	}
	httputil.WriteOK(w, manuscriptListPageJSON(resp))
}

// ---- 更新 / 删除 / 统计 / 收藏点赞列表 ----

// handleUpdateManuscript PUT /api/v1/manuscript/{id} — 更新稿件信息（multipart 或 JSON）。
func (h *ManuscriptHTTPHandler) handleUpdateManuscript(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		httputil.WriteJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"code": 405, "message": "method not allowed", "data": nil})
		return
	}
	uid, ok := httputil.RequireUser(w, r)
	if !ok {
		return
	}
	id, _ := strconv.ParseInt(httputil.PathValue(r, "id"), 10, 64)
	if id <= 0 {
		httputil.WriteJSON(w, http.StatusBadRequest, map[string]interface{}{"code": 400, "message": "invalid manuscript id", "data": nil})
		return
	}
	var req struct {
		Title       string   `json:"title"`
		Description string   `json:"description"`
		CategoryID  int64    `json:"category_id"`
		Tags        []string `json:"tags"`
	}
	contentType := r.Header.Get("Content-Type")
	if strings.Contains(contentType, "multipart/form-data") {
		if err := r.ParseMultipartForm(32 << 20); err != nil { //nolint:gosec // G120: 已显式限制上限
			httputil.WriteJSON(w, http.StatusBadRequest, map[string]interface{}{"code": 400, "message": "invalid multipart form", "data": nil})
			return
		}
		req.Title = r.FormValue("title")
		req.Description = r.FormValue("description")
		catID, _ := strconv.ParseInt(r.FormValue("categoryId"), 10, 64)
		req.CategoryID = catID
		if tags := r.Form["tags"]; len(tags) > 0 {
			req.Tags = tags
		}
	} else {
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			httputil.WriteJSON(w, http.StatusBadRequest, map[string]interface{}{"code": 400, "message": "invalid body", "data": nil})
			return
		}
	}

	var owner int64
	if err := h.db.QueryRowContext(r.Context(), `SELECT user_id FROM manuscripts WHERE id = $1`, id).Scan(&owner); err != nil {
		errors.WriteHTTPError(w, errors.ErrNotFound("manuscript not found"))
		return
	}
	if owner != uid {
		errors.WriteHTTPError(w, errors.ErrPermissionDenied("forbidden"))
		return
	}
	if req.Title != "" {
		_, _ = h.db.ExecContext(r.Context(), `UPDATE manuscripts SET title = $1, updated_at = NOW() WHERE id = $2`, req.Title, id)
	}
	if req.Description != "" {
		_, _ = h.db.ExecContext(r.Context(), `UPDATE manuscripts SET description = $1, updated_at = NOW() WHERE id = $2`, req.Description, id)
	}
	if req.CategoryID > 0 {
		if !h.requireCategory(r.Context(), w, req.CategoryID) {
			return
		}
		_, _ = h.db.ExecContext(r.Context(), `UPDATE manuscripts SET category_id = $1, updated_at = NOW() WHERE id = $2`, req.CategoryID, id)
	}
	if len(req.Tags) > 0 {
		// 清除该稿件所有分P的旧标签，再统一写入新标签，保证多P一致
		_, _ = h.db.ExecContext(r.Context(),
			`DELETE FROM video_tags WHERE video_id IN (SELECT id FROM videos WHERE manuscript_id = $1)`, id)
		for _, t := range req.Tags {
			t = strings.TrimSpace(t)
			if t == "" {
				continue
			}
			var tid int64
			if err := h.db.QueryRowContext(r.Context(),
				`INSERT INTO tags (name) VALUES ($1) ON CONFLICT (name) DO UPDATE SET name = EXCLUDED.name RETURNING id`, t).Scan(&tid); err != nil {
				continue
			}
			_, _ = h.db.ExecContext(r.Context(),
				`INSERT INTO video_tags (video_id, tag_id)
				 SELECT id, $2 FROM videos WHERE manuscript_id = $1 ON CONFLICT DO NOTHING`, id, tid)
		}
	}
	httputil.WriteOK(w, map[string]interface{}{"id": id, "status": "ok"})
}

// handleDeleteManuscript DELETE /api/v1/manuscript/{id} — 删除稿件。
func (h *ManuscriptHTTPHandler) handleDeleteManuscript(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		httputil.WriteJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"code": 405, "message": "method not allowed", "data": nil})
		return
	}
	uid, ok := httputil.RequireUser(w, r)
	if !ok {
		return
	}
	id, _ := strconv.ParseInt(httputil.PathValue(r, "id"), 10, 64)
	if id <= 0 {
		httputil.WriteJSON(w, http.StatusBadRequest, map[string]interface{}{"code": 400, "message": "invalid manuscript id", "data": nil})
		return
	}
	_, err := h.manuscriptSvc.DeleteManuscript(r.Context(), &pb.DeleteManuscriptRequest{Id: id, UserId: uid})
	if err != nil {
		errors.WriteHTTPError(w, err)
		return
	}
	httputil.WriteOK(w, map[string]interface{}{"status": "ok"})
}

// handlePublishManuscript POST /api/v1/manuscript/{id}/publish — 发布稿件（status=3）。
func (h *ManuscriptHTTPHandler) handlePublishManuscript(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		httputil.WriteJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"code": 405, "message": "method not allowed", "data": nil})
		return
	}
	uid, ok := httputil.RequireUser(w, r)
	if !ok {
		return
	}
	id, _ := strconv.ParseInt(httputil.PathValue(r, "id"), 10, 64)
	if id <= 0 {
		httputil.WriteJSON(w, http.StatusBadRequest, map[string]interface{}{"code": 400, "message": "invalid manuscript id", "data": nil})
		return
	}
	if _, err := h.manuscriptSvc.PublishManuscript(r.Context(), &pb.PublishManuscriptRequest{Id: id, UserId: uid}); err != nil {
		errors.WriteHTTPError(w, err)
		return
	}
	httputil.WriteOK(w, map[string]interface{}{"status": "ok"})
}

// handleUnpublishManuscript POST /api/v1/manuscript/{id}/unpublish — 下架稿件（status=-1）。
func (h *ManuscriptHTTPHandler) handleUnpublishManuscript(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		httputil.WriteJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"code": 405, "message": "method not allowed", "data": nil})
		return
	}
	uid, ok := httputil.RequireUser(w, r)
	if !ok {
		return
	}
	id, _ := strconv.ParseInt(httputil.PathValue(r, "id"), 10, 64)
	if id <= 0 {
		httputil.WriteJSON(w, http.StatusBadRequest, map[string]interface{}{"code": 400, "message": "invalid manuscript id", "data": nil})
		return
	}
	if _, err := h.manuscriptSvc.UnpublishManuscript(r.Context(), &pb.UnpublishManuscriptRequest{Id: id, UserId: uid}); err != nil {
		errors.WriteHTTPError(w, err)
		return
	}
	httputil.WriteOK(w, map[string]interface{}{"status": "ok"})
}

// handleUserManuscriptStats GET /api/v1/manuscript/user/{id}/stats — 用户稿件统计。
func (h *ManuscriptHTTPHandler) handleUserManuscriptStats(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(httputil.PathValue(r, "id"), 10, 64)
	if id <= 0 {
		httputil.WriteJSON(w, http.StatusBadRequest, map[string]interface{}{"code": 400, "message": "invalid user id", "data": nil})
		return
	}
	httputil.WriteOK(w, h.manuscriptStatsByUser(r.Context(), id))
}

func (h *ManuscriptHTTPHandler) handleMyManuscriptStats(w http.ResponseWriter, r *http.Request) {
	uid, ok := httputil.RequireUser(w, r)
	if !ok {
		return
	}
	httputil.WriteOK(w, h.manuscriptStatsByUser(r.Context(), uid))
}

// handleMySubtitles 创作者字幕管理：列出当前用户全部视频及其字幕状态（has_subtitle）。
// 对齐 B 站 audience-zimu 页（我的视频/投稿的字幕）。
func (h *ManuscriptHTTPHandler) handleMySubtitles(w http.ResponseWriter, r *http.Request) {
	uid, ok := httputil.RequireUser(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	query := `SELECT m.id, m.title, COALESCE(m.cover_url,''), v.id, v.video_order,
	                 COALESCE(v.title,''), v.duration_seconds, v.has_subtitle, v.process_stage, v.process_status
	          FROM manuscripts m
	          JOIN videos v ON v.manuscript_id = m.id
	          WHERE m.user_id = $1
	          ORDER BY m.updated_at DESC, v.video_order ASC`
	rows, err := h.db.QueryContext(ctx, query, uid)
	if err != nil {
		httputil.WriteJSON(w, http.StatusInternalServerError, map[string]any{"code": 500, "message": "查询失败", "data": nil})
		return
	}
	defer rows.Close()
	list := make([]map[string]any, 0, 16)
	index := map[int64]int{}
	for rows.Next() {
		var mid int64
		var mtitle, mcover string
		var vid int64
		var vorder, dur, hasSub int64
		var vtitle string
		var stage string
		var pstatus int64
		if err := rows.Scan(&mid, &mtitle, &mcover, &vid, &vorder, &vtitle, &dur, &hasSub, &stage, &pstatus); err != nil {
			continue
		}
		di, ok := index[mid]
		if !ok {
			di = len(list)
			index[mid] = di
			list = append(list, map[string]any{
				"manuscriptId": mid,
				"title":        mtitle,
				"cover":        mcover,
				"videos":       []map[string]any{},
			})
		}
		videos := list[di]["videos"].([]map[string]any)
		videos = append(videos, map[string]any{
			"id":              vid,
			"videoOrder":      vorder,
			"title":           vtitle,
			"durationSeconds": dur,
			"hasSubtitle":     hasSub,
			"processStage":    stage,
			"processStatus":   pstatus,
		})
		list[di]["videos"] = videos
	}
	httputil.WriteOK(w, map[string]any{"list": list, "total": len(list)})
}

func (h *ManuscriptHTTPHandler) manuscriptStatsByUser(ctx context.Context, userID int64) map[string]int64 {
	var draft, processing, published, rejected, unpublished int64
	_ = h.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM manuscripts WHERE user_id = $1 AND status = 0`, userID).Scan(&draft)
	_ = h.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM manuscripts WHERE user_id = $1 AND status = 1`, userID).Scan(&processing)
	_ = h.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM manuscripts WHERE user_id = $1 AND status = 3`, userID).Scan(&published)
	_ = h.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM manuscripts WHERE user_id = $1 AND status = 4`, userID).Scan(&rejected)
	_ = h.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM manuscripts WHERE user_id = $1 AND status = -1`, userID).Scan(&unpublished)
	return map[string]int64{
		"draft": draft, "processing": processing, "published": published,
		"rejected": rejected, "unpublished": unpublished,
	}
}

// convertManuscriptStatusParam 将前端 status 字符串映射为后端 status 数值（对齐老版 convertStatusParam）。
// 返回 -100 表示"全部/不过滤"。
func convertManuscriptStatusParam(s string) int32 {
	if s == "" {
		return -100 // 不过滤
	}
	if n, err := strconv.ParseInt(s, 10, 32); err == nil {
		return int32(n)
	}
	switch strings.ToLower(s) {
	case "pending", "reviewing", "draft":
		return 0 // STATUS_PENDING_REVIEW
	case "processing":
		return 1
	case "published":
		return 3
	case "rejected":
		return 4
	case "failed":
		return 5
	case "unpublished":
		return -1
	default:
		return -100
	}
}

// manuscriptListPageJSON 将分页响应转为 {list,total,page,size,totalPages}（对齐老版）。
func manuscriptListPageJSON(resp *pb.ListUserManuscriptsResponse) map[string]interface{} {
	total := resp.Total
	size := resp.PageSize
	if size <= 0 {
		size = 10
	}
	totalPages := int64(0)
	if total > 0 {
		totalPages = (total + int64(size) - 1) / int64(size)
	}
	return map[string]interface{}{
		"list":       manuscriptListToJSON(resp.Manuscripts),
		"total":      total,
		"page":       resp.Page,
		"size":       size,
		"totalPages": totalPages,
	}
}

// manuscriptsByIDs 按 id 集合返回完整稿件列表（保持 id 顺序）。
func (h *ManuscriptHTTPHandler) manuscriptsByIDs(ctx context.Context, ids []int64) []map[string]interface{} {
	out := make([]map[string]interface{}, 0, len(ids))
	for _, id := range ids {
		resp, err := h.manuscriptSvc.GetManuscript(ctx, &pb.GetManuscriptRequest{Id: id})
		if err != nil {
			continue
		}
		out = append(out, manuscriptToMap(resp.Manuscript))
	}
	return out
}

// handleMyCollections GET /api/v1/manuscript/user/collections — 我收藏的稿件。
func (h *ManuscriptHTTPHandler) handleMyCollections(w http.ResponseWriter, r *http.Request) {
	uid, ok := httputil.RequireUser(w, r)
	if !ok {
		return
	}
	page, size := httputil.ParsePageParams(r)
	ids, _ := h.interactionSvc.Repo().GetInteractionIDs(r.Context(), uid, "MANUSCRIPT", "COLLECT")
	// 简单分页：排序后取当前页
	sort.Slice(ids, func(i, j int) bool { return ids[i] > ids[j] })
	start := int((page - 1) * size)
	end := start + int(size)
	if start > len(ids) {
		start = len(ids)
	}
	if end > len(ids) {
		end = len(ids)
	}
	httputil.WriteOK(w, map[string]interface{}{
		"list": h.manuscriptsByIDs(r.Context(), ids[start:end]), "total": len(ids), "page": page, "size": size,
	})
}

// handleMyLikes GET /api/v1/manuscript/user/likes — 我点赞的稿件。
func (h *ManuscriptHTTPHandler) handleMyLikes(w http.ResponseWriter, r *http.Request) {
	uid, ok := httputil.RequireUser(w, r)
	if !ok {
		return
	}
	page, size := httputil.ParsePageParams(r)
	ids, _ := h.interactionSvc.Repo().GetInteractionIDs(r.Context(), uid, "MANUSCRIPT", "LIKE")
	sort.Slice(ids, func(i, j int) bool { return ids[i] > ids[j] })
	start := int((page - 1) * size)
	end := start + int(size)
	if start > len(ids) {
		start = len(ids)
	}
	if end > len(ids) {
		end = len(ids)
	}
	httputil.WriteOK(w, map[string]interface{}{
		"list": h.manuscriptsByIDs(r.Context(), ids[start:end]), "total": len(ids), "page": page, "size": size,
	})
}

// handleMyCoins GET /api/v1/manuscript/user/coins — 我投币的稿件。
func (h *ManuscriptHTTPHandler) handleMyCoins(w http.ResponseWriter, r *http.Request) {
	uid, ok := httputil.RequireUser(w, r)
	if !ok {
		return
	}
	page, size := httputil.ParsePageParams(r)
	ids, _ := h.interactionSvc.Repo().GetInteractionIDs(r.Context(), uid, "MANUSCRIPT", "COIN")
	sort.Slice(ids, func(i, j int) bool { return ids[i] > ids[j] })
	start := int((page - 1) * size)
	end := start + int(size)
	if start > len(ids) {
		start = len(ids)
	}
	if end > len(ids) {
		end = len(ids)
	}
	httputil.WriteOK(w, map[string]interface{}{
		"list": h.manuscriptsByIDs(r.Context(), ids[start:end]), "total": len(ids), "page": page, "size": size,
	})
}

// handleFavoriteFolders GET|POST /api/v1/manuscript/favorite/folders — 收藏夹列表/创建。
func (h *ManuscriptHTTPHandler) handleFavoriteFolders(w http.ResponseWriter, r *http.Request) {
	uid, ok := httputil.RequireUser(w, r)
	if !ok {
		return
	}
	switch r.Method {
	case http.MethodGet:
		rows, err := h.db.QueryContext(r.Context(),
			`SELECT f.id, f.name, COALESCE(fc.cnt,0), COALESCE(fm.cover_url,'')
			 FROM favorite_folders f
			 LEFT JOIN (SELECT folder_id, COUNT(*) AS cnt FROM favorite_folder_videos GROUP BY folder_id) fc ON fc.folder_id = f.id
			 LEFT JOIN LATERAL (
			     SELECT m.cover_url
			     FROM favorite_folder_videos ffv
			     JOIN manuscripts m ON m.id = ffv.manuscript_id
			     WHERE ffv.folder_id = f.id
			     ORDER BY ffv.created_at ASC, ffv.id ASC
			     LIMIT 1
			 ) fm ON true
			 WHERE f.user_id = $1 ORDER BY f.created_at DESC`, uid)
		if err != nil {
			errors.WriteHTTPError(w, errors.ErrInternal("database error"))
			return
		}
		defer rows.Close()
		type folder struct {
			ID         int64  `json:"id"`
			Name       string `json:"name"`
			VideoCount int64  `json:"video_count"`
			Cover      string `json:"cover"`
		}
		list := []folder{}
		for rows.Next() {
			var f folder
			_ = rows.Scan(&f.ID, &f.Name, &f.VideoCount, &f.Cover)
			list = append(list, f)
		}
		httputil.WriteOK(w, list)
	case http.MethodPost:
		var req struct {
			Name string `json:"name"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		if strings.TrimSpace(req.Name) == "" {
			httputil.WriteJSON(w, http.StatusBadRequest, map[string]interface{}{"code": 400, "message": "name required", "data": nil})
			return
		}
		var id int64
		err := h.db.QueryRowContext(r.Context(),
			`INSERT INTO favorite_folders (user_id, name) VALUES ($1,$2) RETURNING id`, uid, req.Name).Scan(&id)
		if err != nil {
			errors.WriteHTTPError(w, errors.ErrInternal("create folder failed"))
			return
		}
		httputil.WriteOK(w, map[string]interface{}{"id": id, "name": req.Name})
	default:
		httputil.WriteJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"code": 405, "message": "method not allowed", "data": nil})
	}
}

func (h *ManuscriptHTTPHandler) handleFavoriteFolderByID(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(httputil.PathValue(r, "id"), 10, 64)
	uid, ok := httputil.RequireUser(w, r)
	if !ok {
		return
	}
	switch r.Method {
	case http.MethodPut:
		var req struct {
			Name string `json:"name"`
		}
		json.NewDecoder(r.Body).Decode(&req)
		if strings.TrimSpace(req.Name) == "" {
			httputil.WriteJSON(w, http.StatusBadRequest, map[string]interface{}{"code": 400, "message": "name required", "data": nil})
			return
		}
		_, err := h.db.ExecContext(r.Context(),
			`UPDATE favorite_folders SET name = $1 WHERE id = $2 AND user_id = $3`, req.Name, id, uid)
		if err != nil {
			errors.WriteHTTPError(w, errors.ErrInternal("update failed"))
			return
		}
		httputil.WriteOK(w, map[string]interface{}{"status": "ok"})
	case http.MethodDelete:
		// FINDING-064 修复：先校验 folder 归属（此前第一个 DELETE 非 owner 作用域，
		// 可破坏他人收藏夹-视频链接）；两 DELETE 均 owner 作用域 + 检查 RowsAffected。
		var folderOwner int64
		if err := h.db.QueryRowContext(r.Context(), `SELECT user_id FROM favorite_folders WHERE id = $1`, id).Scan(&folderOwner); err != nil {
			httputil.WriteJSON(w, http.StatusNotFound, map[string]interface{}{"code": 404, "message": "folder not found", "data": nil})
			return
		}
		if folderOwner != uid {
			httputil.WriteJSON(w, http.StatusForbidden, map[string]interface{}{"code": 403, "message": "forbidden", "data": nil})
			return
		}
		_, _ = h.db.ExecContext(r.Context(),
			`DELETE FROM favorite_folder_videos WHERE folder_id = $1 AND folder_id IN (SELECT id FROM favorite_folders WHERE user_id = $2)`, id, uid)
		res, err := h.db.ExecContext(r.Context(),
			`DELETE FROM favorite_folders WHERE id = $1 AND user_id = $2`, id, uid)
		if err != nil {
			errors.WriteHTTPError(w, errors.ErrInternal("delete failed"))
			return
		}
		if n, _ := res.RowsAffected(); n == 0 {
			httputil.WriteJSON(w, http.StatusNotFound, map[string]interface{}{"code": 404, "message": "folder not found", "data": nil})
			return
		}
		httputil.WriteOK(w, map[string]interface{}{"status": "ok"})
	default:
		httputil.WriteJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"code": 405, "message": "method not allowed", "data": nil})
	}
}

// handleVideoFavoriteFolders GET|PUT /api/v1/manuscript/{id}/favorite/folders
// GET 返回包含该稿件的收藏夹；PUT 以 {folderIds} 全量设置稿件所在收藏夹（仅作用于本人收藏夹）。
func (h *ManuscriptHTTPHandler) handleVideoFavoriteFolders(w http.ResponseWriter, r *http.Request) {
	uid, ok := httputil.RequireUser(w, r)
	if !ok {
		return
	}
	msID, _ := strconv.ParseInt(httputil.PathValue(r, "id"), 10, 64)
	if msID <= 0 {
		httputil.WriteJSON(w, http.StatusBadRequest, map[string]interface{}{"code": 400, "message": "invalid manuscript id", "data": nil})
		return
	}
	switch r.Method {
	case http.MethodGet:
		rows, err := h.db.QueryContext(r.Context(),
			`SELECT ff.id, ff.name FROM favorite_folders ff
			 JOIN favorite_folder_videos ffv ON ffv.folder_id = ff.id
			 WHERE ff.user_id = $1 AND ffv.manuscript_id = $2
			 ORDER BY ff.id`, uid, msID)
		if err != nil {
			errors.WriteHTTPError(w, errors.ErrInternal("database error"))
			return
		}
		defer rows.Close()
		type folder struct {
			ID   int64  `json:"id"`
			Name string `json:"name"`
		}
		list := []folder{}
		for rows.Next() {
			var f folder
			_ = rows.Scan(&f.ID, &f.Name)
			list = append(list, f)
		}
		httputil.WriteOK(w, list)
	case http.MethodPut:
		var req struct {
			FolderIDs []int64 `json:"folderIds"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		tx, err := h.db.BeginTx(r.Context(), nil)
		if err != nil {
			errors.WriteHTTPError(w, errors.ErrInternal("database error"))
			return
		}
		defer tx.Rollback() //nolint:errcheck // 同上
		if _, err := tx.ExecContext(r.Context(),
			`DELETE FROM favorite_folder_videos ffv USING favorite_folders ff
			 WHERE ffv.folder_id = ff.id AND ff.user_id = $1 AND ffv.manuscript_id = $2`, uid, msID); err != nil {
			errors.WriteHTTPError(w, errors.ErrInternal("update failed"))
			return
		}
		for _, fid := range req.FolderIDs {
			if _, err := tx.ExecContext(r.Context(),
				`INSERT INTO favorite_folder_videos (folder_id, manuscript_id)
				 SELECT ff.id, $2 FROM favorite_folders ff WHERE ff.id = $1 AND ff.user_id = $3
				 ON CONFLICT (folder_id, manuscript_id) DO NOTHING`, fid, msID, uid); err != nil {
				errors.WriteHTTPError(w, errors.ErrInternal("update failed"))
				return
			}
		}
		if err := tx.Commit(); err != nil {
			errors.WriteHTTPError(w, errors.ErrInternal("update failed"))
			return
		}
		httputil.WriteOK(w, map[string]interface{}{"status": "ok"})
	default:
		httputil.WriteJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"code": 405, "message": "method not allowed", "data": nil})
	}
}

// handleVideoFavorite POST /api/v1/manuscript/{id}/favorite — 增量加入收藏夹 {folderIds:[...]}
func (h *ManuscriptHTTPHandler) handleVideoFavorite(w http.ResponseWriter, r *http.Request) {
	uid, ok := httputil.RequireUser(w, r)
	if !ok {
		return
	}
	msID, _ := strconv.ParseInt(httputil.PathValue(r, "id"), 10, 64)
	if msID <= 0 || r.Method != http.MethodPost {
		httputil.WriteJSON(w, http.StatusBadRequest, map[string]interface{}{"code": 400, "message": "invalid request", "data": nil})
		return
	}
	var req struct {
		FolderIDs []int64 `json:"folderIds"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	for _, fid := range req.FolderIDs {
		_, _ = h.db.ExecContext(r.Context(),
			`INSERT INTO favorite_folder_videos (folder_id, manuscript_id)
			 SELECT ff.id, $2 FROM favorite_folders ff WHERE ff.id = $1 AND ff.user_id = $3
			 ON CONFLICT (folder_id, manuscript_id) DO NOTHING`, fid, msID, uid)
	}
	httputil.WriteOK(w, map[string]interface{}{"status": "ok"})
}

// handleVideoFavoriteFolderByID DELETE /api/v1/manuscript/{id}/favorite/folders/{folderId} — 从指定收藏夹移除该稿件
func (h *ManuscriptHTTPHandler) handleVideoFavoriteFolderByID(w http.ResponseWriter, r *http.Request) {
	uid, ok := httputil.RequireUser(w, r)
	if !ok {
		return
	}
	msID, _ := strconv.ParseInt(httputil.PathValue(r, "id"), 10, 64)
	folderID, _ := strconv.ParseInt(httputil.PathValue(r, "folderId"), 10, 64)
	if msID <= 0 || folderID <= 0 || r.Method != http.MethodDelete {
		httputil.WriteJSON(w, http.StatusBadRequest, map[string]interface{}{"code": 400, "message": "invalid request", "data": nil})
		return
	}
	if _, err := h.db.ExecContext(r.Context(),
		`DELETE FROM favorite_folder_videos ffv USING favorite_folders ff
		 WHERE ffv.folder_id = ff.id AND ff.id = $1 AND ff.user_id = $2 AND ffv.manuscript_id = $3`,
		folderID, uid, msID); err != nil {
		errors.WriteHTTPError(w, errors.ErrInternal("delete failed"))
		return
	}
	httputil.WriteOK(w, map[string]interface{}{"status": "ok"})
}

// handleFavoriteFolderVideos GET /api/v1/manuscript/favorite/folders/{id}/videos — 收藏夹内稿件列表。
func (h *ManuscriptHTTPHandler) handleFavoriteFolderVideos(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(httputil.PathValue(r, "id"), 10, 64)
	uid, ok := httputil.RequireUser(w, r)
	if !ok {
		return
	}
	if r.Method != http.MethodGet {
		httputil.WriteJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"code": 405, "message": "method not allowed", "data": nil})
		return
	}
	// 校验收藏夹归属
	var owner int64
	err := h.db.QueryRowContext(r.Context(), `SELECT user_id FROM favorite_folders WHERE id = $1`, id).Scan(&owner)
	if err == sql.ErrNoRows {
		httputil.WriteJSON(w, http.StatusNotFound, map[string]interface{}{"code": 404, "message": "folder not found", "data": nil})
		return
	}
	if err != nil {
		errors.WriteHTTPError(w, errors.ErrInternal("database error"))
		return
	}
	if owner != uid {
		httputil.WriteJSON(w, http.StatusForbidden, map[string]interface{}{"code": 403, "message": "forbidden", "data": nil})
		return
	}
	// 排序：latest 最新收藏(默认) / earliest 最早收藏 / play 最多播放 / publish 最新发布
	sortOrder := strings.ToLower(r.URL.Query().Get("sortOrder"))
	orderClause := "ffv.created_at DESC"
	switch sortOrder {
	case "earliest":
		orderClause = "ffv.created_at ASC"
	case "play":
		orderClause = "m.view_count DESC, ffv.created_at DESC"
	case "publish":
		orderClause = "m.created_at DESC, ffv.created_at DESC"
	}
	rows, err := h.db.QueryContext(r.Context(),
		`SELECT ffv.manuscript_id, ffv.created_at AS collect_time
		 FROM favorite_folder_videos ffv
		 JOIN manuscripts m ON m.id = ffv.manuscript_id
		 WHERE ffv.folder_id = $1 ORDER BY `+orderClause, id)
	if err != nil {
		errors.WriteHTTPError(w, errors.ErrInternal("database error"))
		return
	}
	defer rows.Close()
	ids := []int64{}
	collectTimes := map[int64]string{}
	for rows.Next() {
		var mid int64
		var collectTime any
		_ = rows.Scan(&mid, &collectTime)
		ids = append(ids, mid)
		if ct, ok := collectTime.(time.Time); ok {
			collectTimes[mid] = ct.Format(time.RFC3339)
		}
	}
	list := h.manuscriptsByIDs(r.Context(), ids)
	for _, ms := range list {
		if idVal, ok := ms["id"].(int64); ok {
			if ct, ok := collectTimes[idVal]; ok {
				ms["collect_time"] = ct
			}
		}
	}
	httputil.WriteOK(w, list)
}

// ---- 上传分片（web-ts 直传兼容） ----

func uploadWorkDir() string {
	dir := os.Getenv("MYBILIBILI_UPLOAD_DIR")
	if dir == "" {
		dir = filepath.Join(os.TempDir(), "mybilibili-uploads")
	}
	return dir
}

// handleUploadChunk POST /api/v1/manuscript/upload-chunk — 保存单个分片到磁盘。
func (h *ManuscriptHTTPHandler) handleUploadChunk(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		httputil.WriteJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"code": 405, "message": "method not allowed", "data": nil})
		return
	}
	uid, ok := httputil.RequireUser(w, r)
	if !ok {
		return
	}
	if err := r.ParseMultipartForm(64 << 20); err != nil { //nolint:gosec // G120: 已显式限制上限
		httputil.WriteJSON(w, http.StatusBadRequest, map[string]interface{}{"code": 400, "message": "invalid multipart form", "data": nil})
		return
	}
	uploadID := r.FormValue("uploadId")
	if uploadID == "" {
		httputil.WriteJSON(w, http.StatusBadRequest, map[string]interface{}{"code": 400, "message": "uploadId required", "data": nil})
		return
	}
	var owner int64
	if err := h.db.QueryRowContext(r.Context(), `SELECT user_id FROM upload_sessions WHERE id = $1`, uploadID).Scan(&owner); err != nil {
		errors.WriteHTTPError(w, errors.ErrNotFound("upload session not found"))
		return
	}
	if owner != uid {
		errors.WriteHTTPError(w, errors.ErrPermissionDenied("forbidden"))
		return
	}
	partIndex := r.FormValue("partIndex")
	chunkIndex := r.FormValue("chunkIndex")
	if partIndex == "" {
		partIndex = "0"
	}
	if chunkIndex == "" {
		chunkIndex = "0"
	}
	file, _, err := r.FormFile("file")
	if err != nil {
		httputil.WriteJSON(w, http.StatusBadRequest, map[string]interface{}{"code": 400, "message": "file required", "data": nil})
		return
	}
	defer file.Close() //nolint:errcheck // defer 关闭/回滚

	dir := filepath.Join(uploadWorkDir(), uploadID, partIndex)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		errors.WriteHTTPError(w, errors.ErrInternal("create upload dir failed"))
		return
	}
	dst, err := os.Create(filepath.Join(dir, chunkIndex))
	if err != nil {
		errors.WriteHTTPError(w, errors.ErrInternal("create chunk file failed"))
		return
	}
	defer dst.Close()
	if _, err := io.Copy(dst, file); err != nil {
		errors.WriteHTTPError(w, errors.ErrInternal("save chunk failed"))
		return
	}
	_, _ = h.db.ExecContext(r.Context(),
		`UPDATE upload_sessions SET uploaded_chunks = uploaded_chunks + 1, updated_at = NOW() WHERE id = $1`, uploadID)
	httputil.WriteOK(w, map[string]interface{}{"status": "ok", "chunk_index": chunkIndex})
}

// handleUploadCompleteWeb POST /api/v1/manuscript/upload-complete — 合并分片并创建稿件。
func (h *ManuscriptHTTPHandler) handleUploadCompleteWeb(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		httputil.WriteJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"code": 405, "message": "method not allowed", "data": nil})
		return
	}
	uid, ok := httputil.RequireUser(w, r)
	if !ok {
		return
	}
	if err := r.ParseMultipartForm(64 << 20); err != nil { //nolint:gosec // G120: 已显式限制上限
		httputil.WriteJSON(w, http.StatusBadRequest, map[string]interface{}{"code": 400, "message": "invalid multipart form", "data": nil})
		return
	}
	uploadID := r.FormValue("uploadId")
	if uploadID == "" {
		httputil.WriteJSON(w, http.StatusBadRequest, map[string]interface{}{"code": 400, "message": "uploadId required", "data": nil})
		return
	}
	var owner int64
	if err := h.db.QueryRowContext(r.Context(), `SELECT user_id FROM upload_sessions WHERE id = $1`, uploadID).Scan(&owner); err != nil {
		errors.WriteHTTPError(w, errors.ErrNotFound("upload session not found"))
		return
	}
	if owner != uid {
		errors.WriteHTTPError(w, errors.ErrPermissionDenied("forbidden"))
		return
	}

	var title, desc, tags, videos string
	var catID sql.NullInt64
	if err := h.db.QueryRowContext(r.Context(),
		`SELECT title, description, category_id, tags, videos FROM upload_sessions WHERE id = $1`,
		uploadID).Scan(&title, &desc, &catID, &tags, &videos); err != nil {
		errors.WriteHTTPError(w, errors.ErrInternal("load upload session failed"))
		return
	}

	// 封面
	var coverPath string
	cover, coverHeader, err := r.FormFile("cover")
	if err == nil {
		dir := filepath.Join(uploadWorkDir(), uploadID)
		_ = os.MkdirAll(dir, 0o750)
		ext := filepath.Ext(coverHeader.Filename)
		if ext == "" {
			ext = ".jpg"
		}
		coverPath = filepath.Join(dir, "cover"+ext)
		f, err := os.Create(coverPath)
		if err == nil {
			_, _ = io.Copy(f, cover)
			_ = f.Close()
		}
		defer cover.Close() //nolint:errcheck // defer 关闭/回滚
		// 压缩为 WebP
		if webpPath, err := imageutil.CompressAndReplace(coverPath); err == nil {
			coverPath = filepath.Join(dir, webpPath)
		}
	}
	coverURL := ""
	if coverPath != "" {
		coverURL = "/uploads/" + uploadID + "/" + filepath.Base(coverPath)
	}

	// 解析会话中的视频元数据（fileName/size/durationSeconds 等）
	var vv []map[string]interface{}
	_ = json.Unmarshal([]byte(videos), &vv)
	partDirs, _ := os.ReadDir(filepath.Join(uploadWorkDir(), uploadID))
	parts := []int{}
	for _, d := range partDirs {
		if !d.IsDir() {
			continue
		}
		n, err := strconv.Atoi(d.Name())
		if err != nil {
			continue
		}
		parts = append(parts, n)
	}
	sort.Ints(parts)
	if len(parts) == 0 {
		errors.WriteHTTPError(w, errors.ErrInvalidArgument("no uploaded video parts"))
		return
	}

	categoryID := int64(0)
	if catID.Valid {
		categoryID = catID.Int64
	}
	if !h.requireCategory(r.Context(), w, categoryID) {
		return
	}
	// FINDING-058 修复：稿件+视频+标签+upload_session 状态包进同一事务——
	// 任一视频插入失败则整体回滚，不产生孤儿稿件（此前视频失败 continue，稿件 0 视频仍提交）。
	tx, err := h.db.BeginTx(r.Context(), nil)
	if err != nil {
		errors.WriteHTTPError(w, errors.ErrInternal("begin tx failed"))
		return
	}
	defer tx.Rollback() //nolint:errcheck // 提交成功后 return,回滚必失败
	var msID int64
	if err := tx.QueryRowContext(r.Context(),
		`INSERT INTO manuscripts (title, description, cover_url, user_id, category_id, status, review_status, upload_time, updated_at)
		 VALUES ($1,$2,$3,$4,$5,0,0,NOW(),NOW()) RETURNING id`,
		title, desc, coverURL, uid, categoryID).Scan(&msID); err != nil {
		errors.WriteHTTPError(w, errors.ErrInternal("create manuscript failed"))
		return
	}

	var allTags []string
	_ = json.Unmarshal([]byte(tags), &allTags)

	for i, part := range parts {
		chunkFiles, _ := os.ReadDir(filepath.Join(uploadWorkDir(), uploadID, strconv.Itoa(part)))
		chunks := []int{}
		for _, c := range chunkFiles {
			if c.IsDir() {
				continue
			}
			n, err := strconv.Atoi(c.Name())
			if err != nil {
				continue
			}
			chunks = append(chunks, n)
		}
		sort.Ints(chunks)
		partDir := filepath.Join(uploadWorkDir(), uploadID, strconv.Itoa(part))
		mergedPath := filepath.Join(partDir, "merged")
		out, err := os.Create(mergedPath)
		if err != nil {
			continue
		}
		for _, c := range chunks {
			src, err := os.Open(filepath.Join(partDir, strconv.Itoa(c)))
			if err != nil {
				continue
			}
			_, _ = io.Copy(out, src)
			_ = src.Close()
		}
		_ = out.Close()

		playURL := "/uploads/" + uploadID + "/" + strconv.Itoa(part) + "/merged"
		vt := "P" + strconv.Itoa(i+1)
		if i < len(vv) {
			if t, ok := vv[i]["title"].(string); ok && t != "" {
				vt = t
			}
		}
		var vid int64
		if err := tx.QueryRowContext(r.Context(),
			`INSERT INTO videos (manuscript_id, video_order, title, play_url_hd, source_video_url, process_status, upload_time, updated_at)
			 VALUES ($1,$2,$3,$4,$4,0,NOW(),NOW()) RETURNING id`,
			msID, i, vt, playURL).Scan(&vid); err != nil {
			errors.WriteHTTPError(w, errors.ErrInternal("create video failed"))
			return
		}
		for _, t := range allTags {
			t = strings.TrimSpace(t)
			if t == "" {
				continue
			}
			var tid int64
			_ = tx.QueryRowContext(r.Context(),
				`INSERT INTO tags (name) VALUES ($1) ON CONFLICT (name) DO UPDATE SET name = EXCLUDED.name RETURNING id`, t).Scan(&tid)
			_, _ = tx.ExecContext(r.Context(),
				`INSERT INTO video_tags (video_id, tag_id) VALUES ($1,$2) ON CONFLICT DO NOTHING`, vid, tid)
		}
	}
	_, _ = tx.ExecContext(r.Context(),
		`UPDATE upload_sessions SET status = 'uploaded', updated_at = NOW() WHERE id = $1`, uploadID)
	if err := tx.Commit(); err != nil {
		errors.WriteHTTPError(w, errors.ErrInternal("commit tx failed"))
		return
	}
	user.AwardExperience(r.Context(), h.db, uid, 10)
	httputil.WriteOK(w, map[string]interface{}{"manuscript_id": msID, "status": "uploaded"})
}

// ---- 互动 ----

func (h *ManuscriptHTTPHandler) handleInteractionStatus(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(httputil.PathValue(r, "id"), 10, 64)
	if id <= 0 {
		httputil.WriteJSON(w, http.StatusBadRequest, map[string]interface{}{"code": 400, "message": "invalid manuscript id", "data": nil})
		return
	}
	uid := httputil.GetUserIDFromHeader(r)
	statusResp, err := h.interactionSvc.GetInteractionStatus(r.Context(), &pb.GetInteractionStatusRequest{ManuscriptId: id, UserId: uid})
	if err != nil {
		errors.WriteHTTPError(w, err)
		return
	}
	infoResp, err := h.manuscriptSvc.GetManuscript(r.Context(), &pb.GetManuscriptRequest{Id: id})
	if err != nil {
		errors.WriteHTTPError(w, err)
		return
	}
	coined := false
	if uid > 0 {
		coined, _ = h.interactionSvc.Repo().HasInteraction(r.Context(), uid, "MANUSCRIPT", "COIN", id)
	}
	m := infoResp.Manuscript
	httputil.WriteOK(w, map[string]interface{}{
		"liked":        statusResp.Liked,
		"coined":       coined,
		"collected":    statusResp.Collected,
		"likeCount":    m.LikeCount,
		"coinCount":    m.CoinCount,
		"collectCount": m.CollectCount,
	})
}

// handleLike 点赞 / 取消点赞稿件。POST 点赞，DELETE 取消点赞，响应里带最新 likeCount。
//
// @Summary      点赞 / 取消点赞稿件
// @Description  POST 点赞（幂等），DELETE 取消点赞（幂等）。返回当前是否点赞 + 最新 likeCount
// @Tags         manuscript
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      int  true  "稿件 id"
// @Success      200  {object}  string  "Like response"
// @Failure      401  {string}  string  "未登录"
// @Router       /manuscript/{id}/like [post]
// @Router       /manuscript/{id}/like [delete]
func (h *ManuscriptHTTPHandler) handleLike(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(httputil.PathValue(r, "id"), 10, 64)
	uid, ok := httputil.RequireUser(w, r)
	if !ok {
		return
	}
	var resp *pb.LikeManuscriptResponse
	switch r.Method {
	case http.MethodPost:
		out, err := h.interactionSvc.LikeManuscript(r.Context(), &pb.LikeManuscriptRequest{ManuscriptId: id, UserId: uid})
		if err != nil {
			errors.WriteHTTPError(w, err)
			return
		}
		resp = out
	case http.MethodDelete:
		out, err := h.interactionSvc.UnlikeManuscript(r.Context(), &pb.UnlikeManuscriptRequest{ManuscriptId: id, UserId: uid})
		if err != nil {
			errors.WriteHTTPError(w, err)
			return
		}
		resp = &pb.LikeManuscriptResponse{Liked: false, LikeCount: out.LikeCount}
	default:
		httputil.WriteJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"code": 405, "message": "method not allowed", "data": nil})
		return
	}
	httputil.WriteOK(w, map[string]interface{}{
		"liked":     resp.Liked,
		"likeCount": resp.LikeCount,
	})
}

func (h *ManuscriptHTTPHandler) handleCoin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		httputil.WriteJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"code": 405, "message": "method not allowed", "data": nil})
		return
	}
	id, _ := strconv.ParseInt(httputil.PathValue(r, "id"), 10, 64)
	uid, ok := httputil.RequireUser(w, r)
	if !ok {
		return
	}
	count := int32(2)
	if q := r.URL.Query().Get("coinCount"); q != "" {
		n, _ := strconv.ParseInt(q, 10, 32)
		if n > 0 {
			count = int32(n)
		}
	} else {
		var body struct {
			Count int32 `json:"count"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		if body.Count > 0 {
			count = body.Count
		}
	}
	_, err := h.interactionSvc.CoinManuscript(r.Context(), &pb.CoinManuscriptRequest{ManuscriptId: id, UserId: uid, CoinCount: count})
	if err != nil {
		errors.WriteHTTPError(w, err)
		return
	}
	httputil.WriteOK(w, map[string]interface{}{"status": "ok"})
}

func (h *ManuscriptHTTPHandler) handleCollect(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(httputil.PathValue(r, "id"), 10, 64)
	uid, ok := httputil.RequireUser(w, r)
	if !ok {
		return
	}
	switch r.Method {
	case http.MethodPost:
		var body struct {
			FolderId int64 `json:"folderId"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		_, err := h.interactionSvc.CollectManuscript(r.Context(), &pb.CollectManuscriptRequest{ManuscriptId: id, UserId: uid, FolderId: body.FolderId})
		if err != nil {
			errors.WriteHTTPError(w, err)
			return
		}
	case http.MethodDelete:
		_, err := h.interactionSvc.UncollectManuscript(r.Context(), &pb.UncollectManuscriptRequest{ManuscriptId: id, UserId: uid})
		if err != nil {
			errors.WriteHTTPError(w, err)
			return
		}
	default:
		httputil.WriteJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"code": 405, "message": "method not allowed", "data": nil})
		return
	}
	httputil.WriteOK(w, map[string]interface{}{"status": "ok"})
}

func (h *ManuscriptHTTPHandler) handleShare(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		httputil.WriteJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"code": 405, "message": "method not allowed", "data": nil})
		return
	}
	id, _ := strconv.ParseInt(httputil.PathValue(r, "id"), 10, 64)
	uid, ok := httputil.RequireUser(w, r)
	if !ok {
		return
	}
	var body struct {
		Channel string `json:"channel"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	_, err := h.interactionSvc.ShareManuscript(r.Context(), &pb.ShareManuscriptRequest{ManuscriptId: id, UserId: uid, Channel: body.Channel})
	if err != nil {
		errors.WriteHTTPError(w, err)
		return
	}
	httputil.WriteOK(w, map[string]interface{}{"status": "ok"})
}
