package manuscript

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"time"

	"github.com/lib/pq"

	"mybilibili/pkg/models"
	pb "mybilibili/pkg/pb"
)

type Manuscript struct {
	ID              int64
	Title           string
	Description     string
	CoverURL        string
	UserID          int64
	CategoryID      int64
	ViewCount       int64
	LikeCount       int64
	CoinCount       int64
	CollectCount    int64
	ShareCount      int64
	CommentCount    int64
	DanmakuCount    int64
	Status          int32
	ReviewStatus    int32
	ReviewReason    string
	ReviewTime      sql.NullTime
	ReviewerID      sql.NullInt64
	UploadTime      sql.NullTime
	UpdatedAt       sql.NullTime
	Duration        string
	DurationSeconds int32
	SourceType      string
	ExposureWeight  int64
}

type Video struct {
	ID              int64
	ManuscriptID    int64
	VideoOrder      int32
	Title           string
	PlayURLHd       string
	PlayURLSd       string
	PlayURLld       string
	UploadTime      sql.NullTime
	UpdatedAt       sql.NullTime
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

type Tag struct {
	ID   int64
	Name string
}

type ManuscriptRepository struct {
	db *sql.DB
}

func NewManuscriptRepository(db *sql.DB) *ManuscriptRepository {
	return &ManuscriptRepository{db: db}
}

// IncrementViewCount 播放计数 +1（对齐旧版 ManuscriptServiceImpl.incrementViewCount）。
func (r *ManuscriptRepository) IncrementViewCount(ctx context.Context, manuscriptID int64) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE manuscripts SET view_count = view_count + 1, updated_at = NOW() WHERE id = $1`, manuscriptID)
	return err
}

func (r *ManuscriptRepository) DB() *sql.DB { return r.db }

func (r *ManuscriptRepository) FindByID(ctx context.Context, id int64) (*Manuscript, error) {
	m := &Manuscript{}
	err := r.db.QueryRowContext(ctx, `
		SELECT id, title, description, cover_url, user_id, category_id,
		       view_count, like_count, coin_count, collect_count, share_count,
		       comment_count, danmaku_count, status, review_status, COALESCE(review_reason,''),
		       review_time, reviewer_id, upload_time, updated_at, duration, duration_seconds,
		       COALESCE(source_type,'local')
		FROM manuscripts WHERE id = $1`, id,
	).Scan(&m.ID, &m.Title, &m.Description, &m.CoverURL, &m.UserID, &m.CategoryID,
		&m.ViewCount, &m.LikeCount, &m.CoinCount, &m.CollectCount, &m.ShareCount,
		&m.CommentCount, &m.DanmakuCount, &m.Status, &m.ReviewStatus, &m.ReviewReason,
		&m.ReviewTime, &m.ReviewerID, &m.UploadTime, &m.UpdatedAt, &m.Duration, &m.DurationSeconds,
		&m.SourceType)
	if err != nil {
		return nil, err
	}
	return m, nil
}

// FirstVideoIsVertical 取稿件第一个分P（video_order 最小）的横竖屏标记，0=横屏 1=竖屏。
func (r *ManuscriptRepository) FirstVideoIsVertical(ctx context.Context, manuscriptID int64) (int32, error) {
	var isVertical int32
	err := r.db.QueryRowContext(ctx,
		`SELECT is_vertical FROM videos WHERE manuscript_id = $1 ORDER BY video_order ASC, id ASC LIMIT 1`,
		manuscriptID).Scan(&isVertical)
	if err != nil {
		if err == sql.ErrNoRows {
			return 0, nil
		}
		return 0, err
	}
	return isVertical, nil
}

func (r *ManuscriptRepository) FindVideosByManuscriptID(ctx context.Context, manuscriptID int64) ([]*Video, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, manuscript_id, video_order, title,
		       COALESCE(play_url_hd,''), COALESCE(play_url_sd,''), COALESCE(play_url_ld,''),
		       upload_time, updated_at, process_progress, COALESCE(process_stage,''), has_subtitle, has_summary,
		       process_status, COALESCE(process_error,''), COALESCE(source_video_url,''), duration_seconds, is_vertical
		FROM videos WHERE manuscript_id = $1 ORDER BY video_order`, manuscriptID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []*Video
	for rows.Next() {
		v := &Video{}
		if err := rows.Scan(&v.ID, &v.ManuscriptID, &v.VideoOrder, &v.Title,
			&v.PlayURLHd, &v.PlayURLSd, &v.PlayURLld, &v.UploadTime, &v.UpdatedAt,
			&v.ProcessProgress, &v.ProcessStage, &v.HasSubtitle, &v.HasSummary,
			&v.ProcessStatus, &v.ProcessError, &v.SourceVideoURL, &v.DurationSeconds, &v.IsVertical); err != nil {
			return nil, err
		}
		list = append(list, v)
	}
	return list, nil
}

func (r *ManuscriptRepository) FindTagsByVideoID(ctx context.Context, videoID int64) ([]string, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT t.name FROM tags t
		INNER JOIN video_tags vt ON vt.tag_id = t.id
		WHERE vt.video_id = $1`, videoID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tags []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		tags = append(tags, name)
	}
	return tags, nil
}

func (r *ManuscriptRepository) FindCategoryByID(ctx context.Context, id int64) (*models.Category, error) {
	c := &models.Category{}
	err := r.db.QueryRowContext(ctx, `SELECT id, name, parent_id, sort_order FROM categories WHERE id = $1`, id).
		Scan(&c.ID, &c.Name, &c.ParentID, &c.SortOrder)
	if err != nil {
		return nil, err
	}
	return c, nil
}

func (r *ManuscriptRepository) ListByUser(ctx context.Context, userID int64, status int32, page, pageSize int32) ([]*Manuscript, int64, error) {
	where := "WHERE user_id = $1"
	args := []interface{}{userID}
	argN := 2
	// status = -100 表示不过滤（全部）；其他值按精确状态过滤（含 0=pending）
	if status != -100 {
		where += " AND status = $" + itoa(argN)
		args = append(args, status)
		argN++
	}

	var total int64
	err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM manuscripts "+where, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	if page < 1 {
		page = 1
	}
	if page > 1_000_000 {
		page = 1_000_000
	} // FINDING-012: 防 int32 溢出
	offset := (page - 1) * pageSize
	order := " ORDER BY upload_time DESC LIMIT $" + itoa(argN) + " OFFSET $" + itoa(argN+1)
	args = append(args, pageSize, offset)

	rows, err := r.db.QueryContext(ctx, `
		SELECT id, title, description, cover_url, user_id, category_id,
		       view_count, like_count, coin_count, collect_count, share_count,
		       comment_count, danmaku_count, status, review_status, COALESCE(review_reason,''),
		       review_time, reviewer_id, upload_time, updated_at, duration, duration_seconds,
		       COALESCE(source_type,'local')
		FROM manuscripts `+where+order, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var list []*Manuscript
	for rows.Next() {
		m := &Manuscript{}
		if err := rows.Scan(&m.ID, &m.Title, &m.Description, &m.CoverURL, &m.UserID, &m.CategoryID,
			&m.ViewCount, &m.LikeCount, &m.CoinCount, &m.CollectCount, &m.ShareCount,
			&m.CommentCount, &m.DanmakuCount, &m.Status, &m.ReviewStatus, &m.ReviewReason,
			&m.ReviewTime, &m.ReviewerID, &m.UploadTime, &m.UpdatedAt, &m.Duration, &m.DurationSeconds,
			&m.SourceType); err != nil {
			return nil, 0, err
		}
		list = append(list, m)
	}
	return list, total, nil
}

func (r *ManuscriptRepository) ListRecommended(ctx context.Context, seed float64) ([]*Manuscript, error) {
	// 热度主导：热门榜同一套加权分数为主排序因子，随机噪声降到极低权重
	//   - 加权分数（bigint 列必须先转 double precision 再与浮点相加）
	//   - 线性时间偏好：30天内 +0.3，30-90天 +0.15，90-180天 +0.05，更老 +0
	//   - 播放量对数微调 + 流量券曝光加权（对数压缩）
	//   - random()*0.001 仅用于打破完全同分，不再主导顺序
	// setseed 通过 CTE 在同一查询内生效，保持 seed 参数语义。
	rows, err := r.db.QueryContext(ctx, fmt.Sprintf(`
		WITH _seed AS (SELECT setseed(%f) AS _)
		SELECT m.id, m.title, m.description, m.cover_url, m.user_id, m.category_id,
		       m.view_count, m.like_count, m.coin_count, m.collect_count, m.share_count,
		       m.comment_count, m.danmaku_count, m.status, m.review_status, COALESCE(m.review_reason,''),
		       m.review_time, m.reviewer_id, m.upload_time, m.updated_at, m.duration, m.duration_seconds,
		       COALESCE(m.source_type,'local'), COALESCE(m.exposure_weight, 0)
		FROM manuscripts m, _seed
		WHERE m.status = 3 AND m.review_status = 1
		ORDER BY (
		  -- 热度分数：播放1/点赞5/投币10/收藏3/评论2/分享4，主导排序
		  (  GREATEST(m.view_count, 0)::double precision * 1
		   + GREATEST(m.like_count, 0)::double precision * 5
		   + GREATEST(m.coin_count, 0)::double precision * 10
		   + GREATEST(m.collect_count, 0)::double precision * 3
		   + GREATEST(m.comment_count, 0)::double precision * 2
		   + GREATEST(m.share_count, 0)::double precision * 4
		  )
		  + LN(1.0 + GREATEST(m.view_count, 0)::double precision) / 200.0
		  -- 线性时间偏好：30天内 +0.3，30-90天 +0.15，90-180天 +0.05，更老 +0
		  + CASE
		      WHEN NOW() - m.upload_time < INTERVAL '30 days' THEN 0.3
		      WHEN NOW() - m.upload_time < INTERVAL '90 days' THEN 0.15
		      WHEN NOW() - m.upload_time < INTERVAL '180 days' THEN 0.05
		      ELSE 0.0
		    END
		  -- 流量券曝光加权：对数压缩，避免完全压制
		  + LN(1.0 + GREATEST(m.exposure_weight, 0)::double precision) / 10.0
		  -- 极小随机噪声：仅打破同分，不主导排序
		  + random() * 0.001
		) DESC
		LIMIT 20`, seed))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []*Manuscript
	for rows.Next() {
		m := &Manuscript{}
		if err := rows.Scan(&m.ID, &m.Title, &m.Description, &m.CoverURL, &m.UserID, &m.CategoryID,
			&m.ViewCount, &m.LikeCount, &m.CoinCount, &m.CollectCount, &m.ShareCount,
			&m.CommentCount, &m.DanmakuCount, &m.Status, &m.ReviewStatus, &m.ReviewReason,
			&m.ReviewTime, &m.ReviewerID, &m.UploadTime, &m.UpdatedAt, &m.Duration, &m.DurationSeconds,
			&m.SourceType, &m.ExposureWeight); err != nil {
			return nil, err
		}
		list = append(list, m)
	}
	return list, nil
}

func (r *ManuscriptRepository) ListHot(ctx context.Context, seed float64, offset int32) ([]*Manuscript, error) {
	// 热门榜按真实热度排序：播放1/点赞5/投币10/收藏3/评论2/分享4，
	// 同热度时按上传时间、再按 id 做稳定 tie-break，保证分页不漂移。
	// seed 参数保留以兼容现有调用方，但排序本身是确定性的，不再 setseed/random。
	_ = seed
	rows, err := r.db.QueryContext(ctx, `
		SELECT m.id, m.title, m.description, m.cover_url, m.user_id, m.category_id,
		       m.view_count, m.like_count, m.coin_count, m.collect_count, m.share_count,
		       m.comment_count, m.danmaku_count, m.status, m.review_status, COALESCE(m.review_reason,''),
		       m.review_time, m.reviewer_id, m.upload_time, m.updated_at, m.duration, m.duration_seconds,
		       COALESCE(m.source_type,'local'), COALESCE(m.exposure_weight, 0)
		FROM manuscripts m
		WHERE m.status = 3 AND m.review_status = 1
		ORDER BY (
		  (  GREATEST(m.view_count, 0)::double precision * 1
		   + GREATEST(m.like_count, 0)::double precision * 5
		   + GREATEST(m.coin_count, 0)::double precision * 10
		   + GREATEST(m.collect_count, 0)::double precision * 3
		   + GREATEST(m.comment_count, 0)::double precision * 2
		   + GREATEST(m.share_count, 0)::double precision * 4
		  )
		) DESC, m.upload_time DESC, m.id DESC
		LIMIT 20 OFFSET $1`, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []*Manuscript
	for rows.Next() {
		m := &Manuscript{}
		if err := rows.Scan(&m.ID, &m.Title, &m.Description, &m.CoverURL, &m.UserID, &m.CategoryID,
			&m.ViewCount, &m.LikeCount, &m.CoinCount, &m.CollectCount, &m.ShareCount,
			&m.CommentCount, &m.DanmakuCount, &m.Status, &m.ReviewStatus, &m.ReviewReason,
			&m.ReviewTime, &m.ReviewerID, &m.UploadTime, &m.UpdatedAt, &m.Duration, &m.DurationSeconds,
			&m.SourceType, &m.ExposureWeight); err != nil {
			return nil, err
		}
		list = append(list, m)
	}
	return list, nil
}

func (r *ManuscriptRepository) ListByCategory(ctx context.Context, categoryID int64, page, pageSize int32) ([]*Manuscript, int64, error) {
	// 一级分区聚合：若 categoryID 是一级分区(parent_id=0)，包含其所有子分区稿件
	catIDs := r.expandCategoryIDs(ctx, categoryID)

	var total int64
	err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM manuscripts WHERE category_id = ANY($1) AND status = 3`, pq.Array(catIDs)).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	if page < 1 {
		page = 1
	}
	if page > 1_000_000 {
		page = 1_000_000
	} // FINDING-012: 防 int32 溢出
	offset := (page - 1) * pageSize
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, title, description, cover_url, user_id, category_id,
		       view_count, like_count, coin_count, collect_count, share_count,
		       comment_count, danmaku_count, status, review_status, COALESCE(review_reason,''),
		       review_time, reviewer_id, upload_time, updated_at, duration, duration_seconds,
		       COALESCE(source_type,'local')
		FROM manuscripts WHERE category_id = ANY($1) AND status = 3
		ORDER BY upload_time DESC LIMIT $2 OFFSET $3`, pq.Array(catIDs), pageSize, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var list []*Manuscript
	for rows.Next() {
		m := &Manuscript{}
		if err := rows.Scan(&m.ID, &m.Title, &m.Description, &m.CoverURL, &m.UserID, &m.CategoryID,
			&m.ViewCount, &m.LikeCount, &m.CoinCount, &m.CollectCount, &m.ShareCount,
			&m.CommentCount, &m.DanmakuCount, &m.Status, &m.ReviewStatus, &m.ReviewReason,
			&m.ReviewTime, &m.ReviewerID, &m.UploadTime, &m.UpdatedAt, &m.Duration, &m.DurationSeconds,
			&m.SourceType); err != nil {
			return nil, 0, err
		}
		list = append(list, m)
	}
	return list, total, nil
}

// expandCategoryIDs 若 categoryID 是一级分区，返回自身+所有子分区 id；否则返回自身
func (r *ManuscriptRepository) expandCategoryIDs(ctx context.Context, categoryID int64) []int64 {
	ids := []int64{categoryID}
	rows, err := r.db.QueryContext(ctx,
		`SELECT id FROM categories WHERE parent_id = $1`, categoryID)
	if err != nil {
		return ids
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		if rows.Scan(&id) == nil {
			ids = append(ids, id)
		}
	}
	return ids
}

func (r *ManuscriptRepository) ListCategories(ctx context.Context) ([]*models.Category, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, name, parent_id, sort_order FROM categories ORDER BY sort_order, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cats []*models.Category
	for rows.Next() {
		c := &models.Category{}
		if err := rows.Scan(&c.ID, &c.Name, &c.ParentID, &c.SortOrder); err != nil {
			return nil, err
		}
		cats = append(cats, c)
	}
	return cats, nil
}

func (r *ManuscriptRepository) UpdateStatus(ctx context.Context, id, userID int64, status int32) error {
	res, err := r.db.ExecContext(ctx, `UPDATE manuscripts SET status = $1 WHERE id = $2 AND user_id = $3`, status, id, userID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (r *ManuscriptRepository) Delete(ctx context.Context, id, userID int64) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM manuscripts WHERE id = $1 AND user_id = $2`, id, userID)
	return err
}

func (r *ManuscriptRepository) SearchUser(ctx context.Context, userID int64, keyword string, sort string) ([]*Manuscript, error) {
	order := "ORDER BY upload_time DESC"
	if sort == "view" {
		order = "ORDER BY view_count DESC"
	} else if sort == "like" {
		order = "ORDER BY like_count DESC"
	}

	rows, err := r.db.QueryContext(ctx, `
		SELECT id, title, description, cover_url, user_id, category_id,
		       view_count, like_count, coin_count, collect_count, share_count,
		       comment_count, danmaku_count, status, review_status, COALESCE(review_reason,''),
		       review_time, reviewer_id, upload_time, updated_at, duration, duration_seconds,
		       COALESCE(source_type,'local')
		FROM manuscripts WHERE user_id = $1 AND title ILIKE $2 `+order, userID, "%"+keyword+"%")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []*Manuscript
	for rows.Next() {
		m := &Manuscript{}
		if err := rows.Scan(&m.ID, &m.Title, &m.Description, &m.CoverURL, &m.UserID, &m.CategoryID,
			&m.ViewCount, &m.LikeCount, &m.CoinCount, &m.CollectCount, &m.ShareCount,
			&m.CommentCount, &m.DanmakuCount, &m.Status, &m.ReviewStatus, &m.ReviewReason,
			&m.ReviewTime, &m.ReviewerID, &m.UploadTime, &m.UpdatedAt, &m.Duration, &m.DurationSeconds,
			&m.SourceType); err != nil {
			return nil, err
		}
		list = append(list, m)
	}
	return list, nil
}

func (r *ManuscriptRepository) ToPB(m *Manuscript, catName string, uploader *pb.UserInfo, videos []*pb.VideoItem, tags []string, firstVideoID int64, firstVideoPlayURL string) *pb.ManuscriptInfo {
	createdAt := ""
	updatedAt := ""
	if m.UploadTime.Valid {
		createdAt = m.UploadTime.Time.UTC().Format(time.RFC3339)
	}
	if m.UpdatedAt.Valid {
		updatedAt = m.UpdatedAt.Time.UTC().Format(time.RFC3339)
	}

	return &pb.ManuscriptInfo{
		Id:                m.ID,
		Title:             m.Title,
		Description:       m.Description,
		CoverUrl:          m.CoverURL,
		UserId:            m.UserID,
		CategoryId:        m.CategoryID,
		CategoryName:      catName,
		ViewCount:         m.ViewCount,
		LikeCount:         m.LikeCount,
		CoinCount:         m.CoinCount,
		CollectCount:      m.CollectCount,
		ShareCount:        m.ShareCount,
		CommentCount:      m.CommentCount,
		DanmakuCount:      m.DanmakuCount,
		Duration:          m.Duration,
		DurationSeconds:   m.DurationSeconds,
		Status:            m.Status,
		ReviewStatus:      m.ReviewStatus,
		ReviewReason:      m.ReviewReason,
		CreatedAt:         createdAt,
		UpdatedAt:         updatedAt,
		Uploader:          uploader,
		Tags:              tags,
		FirstVideoId:      firstVideoID,
		FirstVideoPlayUrl: firstVideoPlayURL,
		Videos:            videos,
		SourceType:        m.SourceType,
	}
}

func videoToPB(v *Video) *pb.VideoItem {
	return &pb.VideoItem{
		Id:              v.ID,
		Title:           v.Title,
		PlayUrl:         v.PlayURLHd,
		PlayUrlHd:       v.PlayURLHd,
		PlayUrlSd:       v.PlayURLSd,
		PlayUrlLd:       v.PlayURLld,
		DurationSeconds: v.DurationSeconds,
		VideoOrder:      v.VideoOrder,
		ProcessStatus:   v.ProcessStatus,
		ProcessProgress: v.ProcessProgress,
		ProcessStage:    v.ProcessStage,
		ProcessError:    v.ProcessError,
		IsVertical:      v.IsVertical,
	}
}

func itoa(n int) string {
	return strconv.Itoa(n)
}
