package portal

import (
	"context"
	"mybilibili/pkg/httputil"
	"net/http"
	"strconv"
	"time"
)

type Video struct {
	ID          int64     `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	CoverURL    string    `json:"coverUrl"`
	Author      string    `json:"author"`
	UserID      int64     `json:"userId"`
	Views       int64     `json:"views"`
	Duration    string    `json:"duration"`
	UploadedAt  time.Time `json:"uploadedAt"`
}

// Include descendants, since uploads normally belong to a subcategory (e.g.
// 翻唱 under 音乐), rather than to the top-level channel itself.
func (s *Repository) Videos(ctx context.Context, section, sort, keyword string, category int64, page, size int) ([]Video, int, error) {
	root := int64(36)
	if section == "music" {
		root = 3
	}
	const tree = `WITH RECURSIVE channel AS (SELECT id FROM categories WHERE id=$1 UNION SELECT c.id FROM categories c JOIN channel p ON c.parent_id=p.id) `
	const from = ` FROM manuscripts m LEFT JOIN users u ON u.id=m.user_id WHERE m.status=3 AND m.category_id IN (SELECT id FROM channel) AND ($2::bigint=0 OR m.category_id=$2) AND ($3='' OR strpos(lower(m.title),lower($3))>0)`
	var total int
	if err := s.db.QueryRowContext(ctx, tree+`SELECT COUNT(*)`+from, root, category, keyword).Scan(&total); err != nil {
		return nil, 0, err
	}
	order := `m.upload_time DESC,m.id DESC`
	if sort == "hot" {
		order = `m.view_count DESC,m.like_count DESC,m.id DESC`
	}
	rows, err := s.db.QueryContext(ctx, tree+`SELECT m.id,m.title,COALESCE(m.description,''),COALESCE(m.cover_url,''),COALESCE(NULLIF(u.nickname,''),u.username,''),m.user_id,m.view_count,COALESCE(m.duration,''),m.upload_time`+from+` ORDER BY `+order+` LIMIT $4 OFFSET $5`, root, category, keyword, size, (page-1)*size)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	list := make([]Video, 0)
	for rows.Next() {
		var v Video
		if err = rows.Scan(&v.ID, &v.Title, &v.Description, &v.CoverURL, &v.Author, &v.UserID, &v.Views, &v.Duration, &v.UploadedAt); err != nil {
			return nil, 0, err
		}
		list = append(list, v)
	}
	return list, total, rows.Err()
}

func (h *Handler) videos(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		httputil.WriteError(w, 405, "method not allowed")
		return
	}
	section := r.URL.Query().Get("section")
	sort := r.URL.Query().Get("sort")
	if (section != "music" && section != "learning") || (sort != "newest" && sort != "hot") {
		httputil.WriteError(w, 400, "invalid section or sort")
		return
	}
	category, _ := strconv.ParseInt(r.URL.Query().Get("categoryId"), 10, 64)
	page, size := httputil.ParsePageParams(r)
	keyword := r.URL.Query().Get("keyword")
	if page > 100000 || len(keyword) > 300 || category < 0 {
		httputil.WriteError(w, 400, "invalid filter")
		return
	}
	list, total, err := h.repo.Videos(r.Context(), section, sort, keyword, category, int(page), int(size))
	if err != nil {
		httputil.WriteError(w, 500, "视频加载失败")
		return
	}
	httputil.WriteOK(w, map[string]any{"list": list, "total": total, "page": page, "size": size})
}
