package video

import (
	"context"
	"database/sql"
	"time"

	"github.com/lib/pq"
	bvidpkg "mybilibili/pkg/bvid"
	"mybilibili/pkg/models"
	"mybilibili/pkg/repository"
)

type Video struct {
	ID              int64
	BVID            string `json:"bvid"`
	ManuscriptID    int64
	VideoOrder      int32
	Title           string
	PlayURLHD       string
	PlayURLSD       string
	PlayURLLD       string
	UploadTime      time.Time
	UpdatedAt       time.Time
	ProcessProgress int32
	ProcessStage    string
	HasSubtitle     int32
	HasSummary      int32
	ProcessStatus   int32
	ProcessError    string
	SourceVideoURL  string
	DurationSeconds int32
	IsVertical      int32
}

type BannerImage struct {
	ID         int64      `json:"id"`
	Title      string     `json:"title"`
	ImageURL   string     `json:"imageUrl"`
	LinkURL    string     `json:"linkUrl"`
	SortOrder  int32      `json:"sortOrder"`
	Status     int32      `json:"status"`
	Type       int32      `json:"type"`
	CategoryID int64      `json:"categoryId"`
	TimeSlot   string     `json:"timeSlot"`
	StartTime  *time.Time `json:"startTime"`
	EndTime    *time.Time `json:"endTime"`
}

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) GetVideoByID(ctx context.Context, id int64) (*Video, error) {
	v := &Video{}
	err := r.db.QueryRowContext(ctx,
		`SELECT id, COALESCE(bvid,''), manuscript_id, video_order, title, play_url_hd, play_url_sd, play_url_ld,
		        upload_time, updated_at, process_progress, COALESCE(process_stage,''), has_subtitle, has_summary,
		        process_status, COALESCE(process_error,''), source_video_url, duration_seconds, is_vertical
		 FROM videos WHERE id = $1`, id,
	).Scan(&v.ID, &v.BVID, &v.ManuscriptID, &v.VideoOrder, &v.Title,
		&v.PlayURLHD, &v.PlayURLSD, &v.PlayURLLD, &v.UploadTime, &v.UpdatedAt,
		&v.ProcessProgress, &v.ProcessStage, &v.HasSubtitle, &v.HasSummary,
		&v.ProcessStatus, &v.ProcessError, &v.SourceVideoURL, &v.DurationSeconds, &v.IsVertical)
	if err != nil {
		return nil, err
	}
	return v, nil
}

// GetVideoByBVID 按对外 bvid（BV 号）查询，内部解码为 id。
func (r *Repository) GetVideoByBVID(ctx context.Context, bvid string) (*Video, error) {
	id, err := bvidpkg.Decode(bvid)
	if err != nil {
		return nil, err
	}
	return r.GetVideoByID(ctx, id)
}

// BackfillBVID 为历史数据回填 bvid（id 有、bvid 空），返回回填条数。
func (r *Repository) BackfillBVID(ctx context.Context) (int, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id FROM videos WHERE bvid IS NULL OR bvid = ''`)
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return 0, err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return 0, err
	}
	n := 0
	for _, id := range ids {
		if _, err := r.db.ExecContext(ctx,
			`UPDATE videos SET bvid=$1 WHERE id=$2`, bvidpkg.Generate(id), id); err != nil {
			return n, err
		}
		n++
	}
	return n, nil
}

func (r *Repository) ListByManuscript(ctx context.Context, manuscriptID int64) ([]*Video, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, COALESCE(bvid,''), manuscript_id, video_order, title, play_url_hd, play_url_sd, play_url_ld,
		        upload_time, updated_at, process_progress, COALESCE(process_stage,''), has_subtitle, has_summary,
		        process_status, COALESCE(process_error,''), source_video_url, duration_seconds, is_vertical
		 FROM videos WHERE manuscript_id = $1 ORDER BY video_order`, manuscriptID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []*Video
	for rows.Next() {
		v := &Video{}
		if err := rows.Scan(&v.ID, &v.BVID, &v.ManuscriptID, &v.VideoOrder, &v.Title,
			&v.PlayURLHD, &v.PlayURLSD, &v.PlayURLLD, &v.UploadTime, &v.UpdatedAt,
			&v.ProcessProgress, &v.ProcessStage, &v.HasSubtitle, &v.HasSummary,
			&v.ProcessStatus, &v.ProcessError, &v.SourceVideoURL, &v.DurationSeconds, &v.IsVertical); err != nil {
			return nil, err
		}
		list = append(list, v)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return list, nil
}

func (r *Repository) ListUserManuscriptIDs(ctx context.Context, userID int64) ([]int64, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id FROM manuscripts WHERE user_id = $1 ORDER BY id`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return ids, nil
}

func (r *Repository) ListUserVideoIDs(ctx context.Context, userID int64) ([]int64, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT v.id FROM videos v JOIN manuscripts m ON v.manuscript_id = m.id
		 WHERE m.user_id = $1 ORDER BY v.id`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return ids, nil
}

func (r *Repository) BatchDeleteVideos(ctx context.Context, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	_, err := r.db.ExecContext(ctx, `DELETE FROM videos WHERE id = ANY($1)`, pq.Array(ids))
	return err
}

func (r *Repository) ListBanners(ctx context.Context, bannerType int32) ([]*BannerImage, error) {
	return r.listBanners(ctx, bannerType, 0)
}

func (r *Repository) ListCategories(ctx context.Context) ([]*models.Category, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, name, parent_id, sort_order FROM categories ORDER BY sort_order, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []*models.Category
	for rows.Next() {
		c := &models.Category{}
		if err := rows.Scan(&c.ID, &c.Name, &c.ParentID, &c.SortOrder); err != nil {
			return nil, err
		}
		list = append(list, c)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return list, nil
}

func (r *Repository) GetCategoryByID(ctx context.Context, id int64) (*models.Category, error) {
	c := &models.Category{}
	err := r.db.QueryRowContext(ctx, `SELECT id, name, parent_id, sort_order FROM categories WHERE id = $1`, id).
		Scan(&c.ID, &c.Name, &c.ParentID, &c.SortOrder)
	if err != nil {
		return nil, err
	}
	return c, nil
}

func (r *Repository) CreateCategory(ctx context.Context, name string, parentID int64, sortOrder int32) (int64, error) {
	var id int64
	err := r.db.QueryRowContext(ctx,
		`INSERT INTO categories (name, parent_id, sort_order) VALUES ($1, $2, $3) RETURNING id`,
		name, parentID, sortOrder).Scan(&id)
	return id, err
}

func (r *Repository) UpdateCategory(ctx context.Context, id int64, name string, parentID int64, sortOrder int32) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE categories SET name=$1, parent_id=$2, sort_order=$3, updated_at=NOW() WHERE id=$4`,
		name, parentID, sortOrder, id)
	return err
}

func (r *Repository) DeleteCategory(ctx context.Context, id int64) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() //nolint:errcheck // defer 关闭/回滚
	// 二级分区先从一级分区移除（parent 归零，避免被级联误删）
	if _, err := tx.ExecContext(ctx,
		`UPDATE categories SET parent_id = 0 WHERE parent_id = $1`, id); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM categories WHERE id = $1`, id); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *Repository) ListBannersByCategory(ctx context.Context, bannerType int32, categoryID int64) ([]*BannerImage, error) {
	return r.listBanners(ctx, bannerType, categoryID)
}

func (r *Repository) listBanners(ctx context.Context, bannerType int32, categoryID int64) ([]*BannerImage, error) {
	return r.queryBanners(ctx, bannerType, categoryID, false)
}

// ListBannersHistory 返回含已下架/已归档的历史记录（status IN (1,-1)），
// 供管理后台查看往期配置；MinIO 对象从不删除，历史图仍可访问。
func (r *Repository) ListBannersHistory(ctx context.Context, bannerType int32, categoryID int64) ([]*BannerImage, error) {
	return r.queryBanners(ctx, bannerType, categoryID, true)
}

func (r *Repository) queryBanners(ctx context.Context, bannerType int32, categoryID int64, includeHistory bool) ([]*BannerImage, error) {
	statusCond := "status = 1"
	order := " ORDER BY sort_order, id"
	if includeHistory {
		statusCond = "status IN (1, -1)"
		order = " ORDER BY updated_at DESC, id DESC"
	}
	// 可空列一律 COALESCE：lib/pq 遇到 NULL 字符串会中止 Scan，
	// 导致该行之后的 status/type/time_slot 等字段全部落成零值。
	query := `SELECT id, COALESCE(title,''), COALESCE(image_url,''), COALESCE(link_url,''),
		        COALESCE(sort_order,0), COALESCE(status,0), COALESCE(type,0), COALESCE(category_id,0),
		        COALESCE(time_slot,''), start_time, end_time FROM banner_images
		 WHERE type = $1 AND ` + statusCond + ` AND (start_time IS NULL OR start_time <= NOW())
		   AND (end_time IS NULL OR end_time >= NOW())`
	args := []any{bannerType}
	if categoryID > 0 {
		query += ` AND category_id = $2`
		args = append(args, categoryID)
	}
	query += order
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []*BannerImage
	for rows.Next() {
		b := &BannerImage{}
		var st, et sql.NullTime
		if err := rows.Scan(&b.ID, &b.Title, &b.ImageURL, &b.LinkURL, &b.SortOrder, &b.Status, &b.Type, &b.CategoryID, &b.TimeSlot, &st, &et); err != nil {
			return nil, err
		}
		if st.Valid {
			b.StartTime = &st.Time
		}
		if et.Valid {
			b.EndTime = &et.Time
		}
		result = append(result, b)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return result, nil
}

func (r *Repository) CreateBanner(ctx context.Context, b *BannerImage) (int64, error) {
	var id int64
	err := r.db.QueryRowContext(ctx,
		`INSERT INTO banner_images (title, image_url, link_url, sort_order, type, category_id, time_slot, start_time, end_time)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9) RETURNING id`,
		b.Title, b.ImageURL, b.LinkURL, b.SortOrder, b.Type, repository.NullInt64(b.CategoryID), b.TimeSlot, b.StartTime, b.EndTime).Scan(&id)
	return id, err
}

func (r *Repository) UpdateBanner(ctx context.Context, id int64, b *BannerImage) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE banner_images SET title=$1, image_url=$2, link_url=$3, sort_order=$4, status=$5, category_id=$6, time_slot=$7, start_time=$8, end_time=$9 WHERE id=$10`,
		b.Title, b.ImageURL, b.LinkURL, b.SortOrder, b.Status, repository.NullInt64(b.CategoryID), b.TimeSlot, b.StartTime, b.EndTime, id)
	return err
}

// DeleteBanner 采用软删除：只把 status 置为 -1（归档），历史记录继续保留在库中；
// MinIO 对象本身从不删除，往期图片仍可回溯。
func (r *Repository) DeleteBanner(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, `UPDATE banner_images SET status = -1, updated_at = NOW() WHERE id = $1`, id)
	return err
}

func (r *Repository) GetStatistics(ctx context.Context) (map[string]interface{}, error) {
	var msCount, userCount, viewCount, pendingCount, videoCount int64
	// FINDING-061 修复：5 处 Scan 错不再静默（此前忽略 → 全零结果 + nil error）。
	scans := []struct {
		dst  *int64
		call func(dst *int64) error
	}{
		{&msCount, func(d *int64) error { return r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM manuscripts`).Scan(d) }},
		{&userCount, func(d *int64) error { return r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM users`).Scan(d) }},
		{&viewCount, func(d *int64) error { return r.db.QueryRowContext(ctx, `SELECT COALESCE(SUM(view_count),0) FROM manuscripts`).Scan(d) }},
		{&pendingCount, func(d *int64) error { return r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM manuscripts WHERE status = 0`).Scan(d) }},
		{&videoCount, func(d *int64) error { return r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM videos`).Scan(d) }},
	}
	for _, s := range scans {
		if err := s.call(s.dst); err != nil {
			return nil, err
		}
	}
	return map[string]interface{}{
		"manuscript_count": msCount, "user_count": userCount,
		"view_count": viewCount, "pending_count": pendingCount, "video_count": videoCount,
	}, nil
}
