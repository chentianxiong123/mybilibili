package search

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"mybilibili/search/internal/hot"
	"mybilibili/search/internal/profile"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) SearchManuscripts(ctx context.Context, keyword, tag string, categoryID int64, page, size int32) ([]map[string]interface{}, error) {
	offset := (page - 1) * size
	query := `SELECT m.id, m.title, m.description, m.cover_url, m.user_id, m.category_id,
	                 m.view_count, m.like_count,
	                 COALESCE(m.comment_count,0), COALESCE(m.danmaku_count,0),
	                 COALESCE(m.duration,''), m.status, m.upload_time,
	                 COALESCE(u.id,0), COALESCE(u.username,''), COALESCE(u.nickname,''),
	                 COALESCE(u.avatar,''), COALESCE(u.level,0),
	                 COALESCE(fv.is_vertical,0)
	          FROM manuscripts m LEFT JOIN users u ON m.user_id = u.id
	          LEFT JOIN LATERAL (
	            SELECT v.is_vertical FROM videos v
	            WHERE v.manuscript_id = m.id
	            ORDER BY v.video_order ASC, v.id ASC LIMIT 1
	          ) fv ON true
	          WHERE m.status = 3`
	var args []interface{}
	kwIdx := 0
	if keyword != "" {
		args = append(args, keyword)
		kwIdx = len(args)
		query += ` AND m.search_vector @@ plainto_tsquery('zh_cn', $1)`
	}
	if tag != "" {
		args = append(args, tag)
		tagIdx := len(args)
		query += fmt.Sprintf(` AND EXISTS (
			SELECT 1 FROM video_tags vt JOIN tags t ON vt.tag_id = t.id JOIN videos v ON v.id = vt.video_id
			WHERE v.manuscript_id = m.id AND t.name = $%d
		)`, tagIdx)
	}
	if categoryID > 0 {
		args = append(args, categoryID)
		query += fmt.Sprintf(` AND m.category_id = $%d`, len(args))
	}
	if kwIdx > 0 {
		query += fmt.Sprintf(` ORDER BY ts_rank_cd(m.search_vector, plainto_tsquery('zh_cn', $%d)) DESC, m.view_count DESC, m.upload_time DESC`, kwIdx)
	} else {
		query += ` ORDER BY m.upload_time DESC`
	}
	query += fmt.Sprintf(` LIMIT $%d OFFSET $%d`, len(args)+1, len(args)+2)
	args = append(args, size, offset)
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanManuscriptRows(rows)
}

// scanManuscriptRows 是搜索与相关推荐共用的行映射（19 列，列顺序见 SearchManuscripts）。
func scanManuscriptRows(rows *sql.Rows) ([]map[string]interface{}, error) {
	var list []map[string]interface{}
	for rows.Next() {
		var id, userID, catID, viewCount, likeCount, commentCount, danmakuCount, status int64
		var title, desc, cover, duration, uploadTime string
		var uid, ulevel, isVertical int64
		var uname, unick, uavatar string
		if err := rows.Scan(&id, &title, &desc, &cover, &userID, &catID,
			&viewCount, &likeCount, &commentCount, &danmakuCount,
			&duration, &status, &uploadTime,
			&uid, &uname, &unick, &uavatar, &ulevel, &isVertical); err != nil {
			// FINDING-037 修复：扫描失败返回错误（此前忽略 → 全零垃圾行 + nil error）。
			return nil, err
		}
		uploader := map[string]interface{}{
			"id": uid, "name": unick, "username": uname, "nickname": unick,
			"avatar": uavatar, "level": ulevel,
		}
		list = append(list, map[string]interface{}{
			"id": id, "title": title, "description": desc, "cover_url": cover,
			"user_id": userID, "category_id": catID, "view_count": viewCount,
			"like_count": likeCount, "comment_count": commentCount, "danmaku_count": danmakuCount,
			"duration": duration, "status": status, "upload_time": uploadTime,
			"is_vertical": isVertical,
			"uploader":    uploader,
		})
	}
	return list, nil
}

func (r *Repository) SearchUsers(ctx context.Context, keyword string, page, size int32) ([]map[string]interface{}, error) {
	offset := (page - 1) * size
	query := `SELECT u.id, u.username, u.nickname, COALESCE(u.avatar,''), COALESCE(u.signature,''),
	                 COALESCE(u.level,1), COALESCE(u.follower_count,0), COALESCE(u.manuscript_count,0)
	          FROM users u
	          WHERE u.status = 1`
	var args []interface{}
	kwIdx := 0
	if keyword != "" {
		args = append(args, keyword)
		kwIdx = len(args)
		query += fmt.Sprintf(` AND (u.username ILIKE '%%' || $%d || '%%' OR u.nickname ILIKE '%%' || $%d || '%%')`, kwIdx, kwIdx)
	}
	query += ` ORDER BY u.follower_count DESC, u.id ASC`
	query += fmt.Sprintf(` LIMIT $%d OFFSET $%d`, len(args)+1, len(args)+2)
	args = append(args, size, offset)
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []map[string]interface{}
	for rows.Next() {
		var id, level, followerCount, manuscriptCount int64
		var username, nickname, avatar, signature string
		if err := rows.Scan(&id, &username, &nickname, &avatar, &signature, &level, &followerCount, &manuscriptCount); err != nil {
			return nil, err
		}
		list = append(list, map[string]interface{}{
			"mid":      id,
			"username": username,
			"name":     nickname,
			"face":     avatar,
			"sign":     signature,
			"level":    level,
			"fans":     followerCount,
			"follower": followerCount,
			"videos":   manuscriptCount,
		})
	}
	return list, nil
}

func (r *Repository) CountByKeyword(ctx context.Context, keyword string) (int64, int64, error) {
	var videoCount, userCount int64
	if keyword == "" {
		return 0, 0, fmt.Errorf("keyword required")
	}
	err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM manuscripts m
		 WHERE m.status = 3 AND m.search_vector @@ plainto_tsquery('zh_cn', $1)`, keyword).Scan(&videoCount)
	if err != nil {
		return 0, 0, err
	}
	err = r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM users u
		 WHERE u.status = 1 AND (u.username ILIKE '%' || $1 || '%' OR u.nickname ILIKE '%' || $1 || '%')`, keyword).Scan(&userCount)
	if err != nil {
		return 0, 0, err
	}
	return videoCount, userCount, nil
}

// RecommendRelated 按"同分类 或 共享标签"召回相关稿件，排除自身。
// 原来这里直接调 SearchManuscripts("", "", categoryID=0) → 永远返回最新投稿。
// 用相关子查询拿到源稿件的分类/标签，保持单条 SQL，避免额外往返。
func (r *Repository) RecommendRelated(ctx context.Context, manuscriptID, size int32) ([]map[string]interface{}, error) {
	query := `SELECT m.id, m.title, m.description, m.cover_url, m.user_id, m.category_id,
	                 m.view_count, m.like_count,
	                 COALESCE(m.comment_count,0), COALESCE(m.danmaku_count,0),
	                 COALESCE(m.duration,''), m.status, m.upload_time,
	                 COALESCE(u.id,0), COALESCE(u.username,''), COALESCE(u.nickname,''),
	                 COALESCE(u.avatar,''), COALESCE(u.level,0),
	                 COALESCE(fv.is_vertical,0)
	          FROM manuscripts m LEFT JOIN users u ON m.user_id = u.id
	          LEFT JOIN LATERAL (
	            SELECT v.is_vertical FROM videos v
	            WHERE v.manuscript_id = m.id
	            ORDER BY v.video_order ASC, v.id ASC LIMIT 1
	          ) fv ON true
	          WHERE m.status = 3 AND m.id <> $1
	            AND (
	              m.category_id = (SELECT category_id FROM manuscripts WHERE id = $1)
	              OR EXISTS (
	                SELECT 1 FROM videos v
	                JOIN video_tags vt ON vt.video_id = v.id
	                JOIN tags t ON t.id = vt.tag_id
	                WHERE v.manuscript_id = m.id
	                  AND t.name IN (
	                    SELECT t2.name FROM videos v2
	                    JOIN video_tags vt2 ON vt2.video_id = v2.id
	                    JOIN tags t2 ON t2.id = vt2.tag_id
	                    WHERE v2.manuscript_id = $1
	                  )
	              )
	            )
	          -- 内容相似度：同分类优先，其次标题全文相似，最后热度兜底。
	          ORDER BY (m.category_id = (SELECT category_id FROM manuscripts WHERE id = $1)) DESC,
	                   ts_rank_cd(
	                     COALESCE(m.search_vector, to_tsvector('simple', COALESCE(m.title,''))),
	                     plainto_tsquery('zh_cn', (SELECT title FROM manuscripts WHERE id = $1))
	                   ) DESC,
	                   m.view_count DESC, m.upload_time DESC
	          LIMIT $2`
	rows, err := r.db.QueryContext(ctx, query, manuscriptID, size)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanManuscriptRows(rows)
}

// RecommendForYou 按画像分类/标签加权召回。categoryBoost/tagBoost 来自管理端配置；
// 画像为空或个性化关闭时调用方直接走 HotRecommend 热度回退，不进这里。
func (r *Repository) RecommendForYou(ctx context.Context, prefs *profile.Preferences, categoryBoost, tagBoost float64, topCategories, topTags, size int) ([]map[string]interface{}, error) {
	catIDs := topWeightedCategories(prefs, topCategories)
	tags := topWeightedTags(prefs, topTags)
	if len(catIDs) == 0 && len(tags) == 0 {
		return nil, nil
	}
	args := []interface{}{}
	catPlaceholders := ""
	if len(catIDs) > 0 {
		parts := make([]string, 0, len(catIDs))
		for _, id := range catIDs {
			args = append(args, id)
			parts = append(parts, fmt.Sprintf("$%d", len(args)))
		}
		catPlaceholders = strings.Join(parts, ",")
	}
	tagPlaceholders := ""
	if len(tags) > 0 {
		parts := make([]string, 0, len(tags))
		for _, t := range tags {
			args = append(args, t)
			parts = append(parts, fmt.Sprintf("$%d", len(args)))
		}
		tagPlaceholders = strings.Join(parts, ",")
	}

	score := "0"
	if catPlaceholders != "" {
		score += fmt.Sprintf(" + (CASE WHEN m.category_id IN (%s) THEN $%d ELSE 0 END)", catPlaceholders, len(args)+1)
		args = append(args, categoryBoost)
	}
	if tagPlaceholders != "" {
		score += fmt.Sprintf(` + (CASE WHEN EXISTS (
			SELECT 1 FROM videos v
			JOIN video_tags vt ON vt.video_id = v.id
			JOIN tags t ON t.id = vt.tag_id
			WHERE v.manuscript_id = m.id AND t.name IN (%s)
		) THEN $%d ELSE 0 END)`, tagPlaceholders, len(args)+1)
		args = append(args, tagBoost)
	}

	query := `SELECT m.id, m.user_id, m.title, m.cover_url, m.view_count, m.like_count, m.comment_count, m.upload_time, m.duration_seconds,
	                 u.id, u.username, u.nickname, u.avatar, u.level,
	                 COALESCE(fv.is_vertical,0)
	          FROM manuscripts m LEFT JOIN users u ON m.user_id = u.id
	          LEFT JOIN LATERAL (
	            SELECT v.is_vertical FROM videos v
	            WHERE v.manuscript_id = m.id
	            ORDER BY v.video_order ASC, v.id ASC LIMIT 1
	          ) fv ON true
	          WHERE m.status = 3`
	if catPlaceholders != "" && tagPlaceholders != "" {
		query += fmt.Sprintf(` AND (m.category_id IN (%s) OR EXISTS (
			SELECT 1 FROM videos v
			JOIN video_tags vt ON vt.video_id = v.id
			JOIN tags t ON t.id = vt.tag_id
			WHERE v.manuscript_id = m.id AND t.name IN (%s)
		))`, catPlaceholders, tagPlaceholders)
	} else if catPlaceholders != "" {
		query += fmt.Sprintf(` AND m.category_id IN (%s)`, catPlaceholders)
	} else {
		query += fmt.Sprintf(` AND EXISTS (
			SELECT 1 FROM videos v
			JOIN video_tags vt ON vt.video_id = v.id
			JOIN tags t ON t.id = vt.tag_id
			WHERE v.manuscript_id = m.id AND t.name IN (%s)
		)`, tagPlaceholders)
	}
	query += fmt.Sprintf(` ORDER BY (%s) DESC, m.view_count DESC, m.upload_time DESC LIMIT $%d`, score, len(args)+1)
	args = append(args, size)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanHotRows(rows)
}

// topWeightedCategories/topWeightedTags 取权重最高的前 N 个画像键。
// CategoryWeights 的键是 category_id 字符串；兼容只有去重列表的老画像。
func topWeightedCategories(prefs *profile.Preferences, limit int) []int64 {
	if prefs == nil || limit <= 0 {
		return nil
	}
	type weighted struct {
		id     int64
		weight int
	}
	items := make([]weighted, 0, len(prefs.FavoriteCategories))
	for _, id := range prefs.FavoriteCategories {
		items = append(items, weighted{id: id, weight: prefs.CategoryWeights[strconv.FormatInt(id, 10)]})
	}
	for key, w := range prefs.CategoryWeights {
		id, err := strconv.ParseInt(key, 10, 64)
		if err != nil {
			continue
		}
		found := false
		for i := range items {
			if items[i].id == id {
				items[i].weight = w
				found = true
				break
			}
		}
		if !found {
			items = append(items, weighted{id: id, weight: w})
		}
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].weight != items[j].weight {
			return items[i].weight > items[j].weight
		}
		return items[i].id < items[j].id
	})
	if len(items) > limit {
		items = items[:limit]
	}
	out := make([]int64, 0, len(items))
	for _, it := range items {
		if it.id > 0 {
			out = append(out, it.id)
		}
	}
	return out
}

func topWeightedTags(prefs *profile.Preferences, limit int) []string {
	if prefs == nil || limit <= 0 {
		return nil
	}
	type weighted struct {
		name   string
		weight int
	}
	items := make([]weighted, 0, len(prefs.Tags))
	for _, t := range prefs.Tags {
		items = append(items, weighted{name: t, weight: prefs.TagWeights[t]})
	}
	for t, w := range prefs.TagWeights {
		found := false
		for i := range items {
			if items[i].name == t {
				items[i].weight = w
				found = true
				break
			}
		}
		if !found {
			items = append(items, weighted{name: t, weight: w})
		}
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].weight != items[j].weight {
			return items[i].weight > items[j].weight
		}
		return items[i].name < items[j].name
	})
	if len(items) > limit {
		items = items[:limit]
	}
	out := make([]string, 0, len(items))
	for _, it := range items {
		if it.name != "" {
			out = append(out, it.name)
		}
	}
	return out
}

func (r *Repository) GetRecommendConfig(ctx context.Context) (string, error) {
	var config string
	err := r.db.QueryRowContext(ctx,
		`SELECT config_json FROM recommend_configs WHERE config_key = 'default'`).Scan(&config)
	return config, err
}

func (r *Repository) UpdateRecommendConfig(ctx context.Context, configJSON, updatedBy string) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO recommend_configs (config_key, config_json, updated_by)
		 VALUES ('default', $1, $2)
		 ON CONFLICT (config_key) DO UPDATE SET config_json = $1, updated_by = $2, updated_at = NOW()`,
		configJSON, updatedBy)
	return err
}

type Service struct {
	repo    *Repository
	hotRepo *hot.Repository
}

func NewService(repo *Repository, hotRepo *hot.Repository) *Service {
	return &Service{repo: repo, hotRepo: hotRepo}
}

func (s *Service) Search(ctx context.Context, keyword, tag string, categoryID int64, page, size int32) ([]map[string]interface{}, error) {
	if keyword != "" && s.hotRepo != nil {
		_ = s.hotRepo.Increment(ctx, keyword)
	}
	return s.repo.SearchManuscripts(ctx, keyword, tag, categoryID, page, size)
}

func (s *Service) SearchUsers(ctx context.Context, keyword string, page, size int32) ([]map[string]interface{}, error) {
	return s.repo.SearchUsers(ctx, keyword, page, size)
}

func (s *Service) Count(ctx context.Context, keyword string) (int64, int64, error) {
	return s.repo.CountByKeyword(ctx, keyword)
}

func (s *Service) Hot(ctx context.Context) ([]map[string]interface{}, error) {
	if s.hotRepo != nil {
		list, err := s.hotRepo.Top(ctx, 10)
		if err != nil {
			return nil, err // FINDING-005 修复：后端故障不再被当作"无热搜"吞掉
		}
		return list, nil
	}
	return []map[string]interface{}{}, nil
}

func (s *Service) Suggest(ctx context.Context, keyword string, size int32) ([]string, error) {
	if keyword == "" {
		return []string{}, nil
	}
	rows, err := s.repo.db.QueryContext(ctx,
		`SELECT title FROM manuscripts WHERE status = 3 AND title ILIKE $1
		 ORDER BY view_count DESC LIMIT $2`, "%"+keyword+"%", size)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var t string
		if err := rows.Scan(&t); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, nil
}

func (s *Service) Related(ctx context.Context, manuscriptID int64, size int32) ([]map[string]interface{}, error) {
	// 钳制到 int32 范围，避免 G115 溢出导致推荐到错误稿件。
	if manuscriptID > 2147483647 {
		manuscriptID = 2147483647
	} else if manuscriptID < -2147483648 {
		manuscriptID = -2147483648
	}
	return s.repo.RecommendRelated(ctx, int32(manuscriptID), size)
}

// recommendParams 是 recommend_configs 中当前真正参与推荐计算的参数。
//
// 已生效：personalized / categoryBoost / tagBoost / topCategoryCount / topTagCount /
//
//	candidateMultiplier（召回池 = size × 倍数，钳制到 50）/ shuffleWindowSize（窗口内确定性轮转）/
//	enableCF（ForYou 是否在画像召回之外再补一路协同；related/content 路径默认就走 CF）。
//
// 预留（管理端仍可读写，但后端未消费，避免假装生效）：
//   - 画像侧：profileDecayFactor / watchWeight / likeWeight / collectWeight
//     （画像权重使用 PROFILE_DECAY_DAYS 环境变量，计次固定为 1）
//   - 排序侧：freshnessBoost / freshnessWindowDays /
//     hotRandomWeight / personalizedRandomWeight / hotFillMinCount
//   - 限流侧：refresh_interval / for_you_size / related_size / hot_size /
//     viewDeduplicationMinutes / sentinel*Qps（由各自中间件/网关消费）
type recommendParams struct {
	Personalized        bool    `json:"personalized"`
	CategoryBoost       float64 `json:"categoryBoost"`
	TagBoost            float64 `json:"tagBoost"`
	TopCategoryCount    int     `json:"topCategoryCount"`
	TopTagCount         int     `json:"topTagCount"`
	CandidateMultiplier int     `json:"candidateMultiplier"`
	ShuffleWindowSize   int     `json:"shuffleWindowSize"`
	EnableCF            bool    `json:"enableCF"`
}

func parseRecommendParams(raw string) recommendParams {
	p := recommendParams{
		Personalized: true, CategoryBoost: 1, TagBoost: 1,
		TopCategoryCount: 5, TopTagCount: 10,
		CandidateMultiplier: 1, ShuffleWindowSize: 0, EnableCF: false,
	}
	if raw != "" {
		_ = json.Unmarshal([]byte(raw), &p)
	}
	if p.CategoryBoost <= 0 {
		p.CategoryBoost = 1
	}
	if p.TagBoost <= 0 {
		p.TagBoost = 1
	}
	if p.TopCategoryCount <= 0 {
		p.TopCategoryCount = 5
	}
	if p.TopTagCount <= 0 {
		p.TopTagCount = 10
	}
	if p.CandidateMultiplier <= 0 {
		p.CandidateMultiplier = 1
	}
	if p.ShuffleWindowSize < 0 {
		p.ShuffleWindowSize = 0
	}
	return p
}

// ForYou 个性化推荐：登录用户先读画像，按配置权重做 category/tag 召回；
// 匿名、无画像、画像为空或 personalized=false 时统一回退热度榜。
func (s *Service) ForYou(ctx context.Context, userID int64, size int32) ([]map[string]interface{}, error) {
	if userID <= 0 {
		return s.HotRecommend(ctx, 0, size)
	}
	prefs, err := profile.ReadPreferences(ctx, s.repo.db, userID)
	if err != nil || prefs == nil {
		return s.HotRecommend(ctx, 0, size)
	}
	raw, _ := s.repo.GetRecommendConfig(ctx) // 无配置行 → 用默认值
	params := parseRecommendParams(raw)
	if !params.Personalized {
		return s.HotRecommend(ctx, 0, size)
	}
	pool := candidatePoolSize(int(size), params.CandidateMultiplier)
	list, err := s.repo.RecommendForYou(ctx, prefs, params.CategoryBoost, params.TagBoost,
		params.TopCategoryCount, params.TopTagCount, pool)
	if err != nil || len(list) == 0 {
		return s.HotRecommend(ctx, 0, size)
	}
	// 画像召回 SQL 已经带 category/tag boost，作为一路"内容召回"参与混合时给统一分。
	// enableCF 默认关闭：不打开时不发任何额外查询（老配置行为不变）。
	if params.EnableCF {
		similar, err := s.repo.CountSimilarUsers(ctx, userID)
		if err == nil && similar >= cfMinSimilarUsers {
			cfSize := pool
			if int64(cfSize) < cfMinCandidates {
				cfSize = int(cfMinCandidates)
			}
			cfRows, err := s.repo.RecommendCollaborative(ctx, userID, 0, int64(cfSize))
			if err == nil && int64(len(cfRows)) >= cfMinCandidates {
				for _, item := range list {
					item["_recall_score"] = 1
				}
				list = rankAndTrim(mergeRecallGroups(list, cfRows), int(size), 0)
			}
		}
	}
	if len(list) > int(size) {
		list = list[:int(size)]
	}
	if params.ShuffleWindowSize > 0 {
		list = rankAndTrim(list, int(size), params.ShuffleWindowSize)
	}
	return list, nil
}

func (s *Service) HotRecommend(ctx context.Context, categoryID int64, size int32) ([]map[string]interface{}, error) {
	// int32 → int64 是安全的，避免新增 G115（int64 → int32 才有溢出风险）。
	return s.repo.HotRecommend(ctx, categoryID, int64(size))
}

// scanHotRows 是热度/个性化推荐共用的行映射（列顺序见 HotRecommend）。
func scanHotRows(rows *sql.Rows) ([]map[string]interface{}, error) {
	var out []map[string]interface{}
	for rows.Next() {
		var id, userID, views, likes, comments, durSec, isVertical int64
		var title, cover string
		var created time.Time
		var uid, ulevel int64
		var uname, unick, uavatar string
		if err := rows.Scan(&id, &userID, &title, &cover, &views, &likes, &comments, &created, &durSec,
			&uid, &uname, &unick, &uavatar, &ulevel, &isVertical); err != nil {
			return nil, err
		}
		item := hotItem(id, userID, views, likes, comments, durSec, isVertical,
			title, cover, created, uid, ulevel, uname, unick, uavatar, 0)
		delete(item, "_recall_score") // 纯热度路径没有召回分，不暴露内部字段
		out = append(out, item)
	}
	return out, nil
}

func (s *Service) GetRecommendConfig(ctx context.Context) (string, error) {
	return s.repo.GetRecommendConfig(ctx)
}

func (s *Service) UpdateRecommendConfig(ctx context.Context, configJSON, updatedBy string) error {
	return s.repo.UpdateRecommendConfig(ctx, configJSON, updatedBy)
}

func (s *Service) IncrementHotSearch(ctx context.Context, keyword string) error {
	if s.hotRepo == nil {
		return nil
	}
	// 空关键词不得进热搜榜：ZIncrBy 会凭空造出一个空串 member，顶到 rank 1
	if strings.TrimSpace(keyword) == "" {
		return nil
	}
	return s.hotRepo.Increment(ctx, keyword)
}

func (s *Service) SetKeyword(ctx context.Context, keyword string, score, rank int) error {
	if s.hotRepo == nil {
		return nil
	}
	_ = s.hotRepo.UpdateScore(ctx, keyword, float64(score))
	return s.hotRepo.SetRank(ctx, keyword, int64(rank))
}

func (s *Service) SetRank(ctx context.Context, keyword string, rank int) error {
	if s.hotRepo == nil {
		return nil
	}
	return s.hotRepo.SetRank(ctx, keyword, int64(rank))
}

func (s *Service) SetScore(ctx context.Context, keyword string, score int) error {
	if s.hotRepo == nil {
		return nil
	}
	return s.hotRepo.UpdateScore(ctx, keyword, float64(score))
}

func (s *Service) GetKeyword(ctx context.Context, keyword string) (map[string]interface{}, error) {
	if s.hotRepo == nil {
		return nil, context.Canceled
	}
	item, err := s.hotRepo.Get(ctx, keyword)
	if err != nil {
		return nil, err
	}
	return item, nil
}

func (s *Service) GetScore(ctx context.Context, keyword string) (int64, error) {
	if s.hotRepo == nil {
		return 0, context.Canceled
	}
	item, err := s.hotRepo.Get(ctx, keyword)
	if err != nil {
		return 0, err
	}
	score, _ := item["score"].(int64)
	return score, nil
}

func (s *Service) CleanExpiredHotSearch(ctx context.Context) error {
	if s.hotRepo == nil {
		return nil
	}
	return s.hotRepo.CleanExpired(ctx, 100)
}

func (s *Service) DeleteOne(ctx context.Context, keyword string) error {
	if s.hotRepo == nil {
		return nil
	}
	return s.hotRepo.Delete(ctx, keyword)
}

func (s *Service) CountIndexed(ctx context.Context) (int64, error) {
	var count int64
	err := s.repo.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM manuscripts WHERE search_vector IS NOT NULL`).Scan(&count)
	return count, err
}

type IndexStatus struct {
	Engine         string  `json:"engine"`
	Config         string  `json:"config"`
	IndexName      string  `json:"indexName"`
	TotalCount     int64   `json:"totalCount"`
	PublishedCount int64   `json:"publishedCount"`
	IndexedCount   int64   `json:"indexedCount"`
	NullCount      int64   `json:"nullCount"`
	Coverage       float64 `json:"coverage"`
	GINIndex       bool    `json:"ginIndex"`
	Trigger        bool    `json:"trigger"`
	Health         string  `json:"health"`
}

func (s *Service) GetIndexStatus(ctx context.Context) (*IndexStatus, error) {
	st := &IndexStatus{
		Engine:    "postgres-fts",
		Config:    "zh_cn (zhparser)",
		IndexName: "manuscripts",
	}
	var total, published, indexed, nullCount int64
	err := s.repo.db.QueryRowContext(ctx, `
		SELECT
			(SELECT COUNT(*) FROM manuscripts),
			(SELECT COUNT(*) FROM manuscripts WHERE status = 3),
			(SELECT COUNT(*) FROM manuscripts WHERE search_vector IS NOT NULL),
			(SELECT COUNT(*) FROM manuscripts WHERE search_vector IS NULL)`).Scan(&total, &published, &indexed, &nullCount)
	if err != nil {
		return nil, err
	}
	st.TotalCount = total
	st.PublishedCount = published
	st.IndexedCount = indexed
	st.NullCount = nullCount
	if total > 0 {
		st.Coverage = float64(indexed) / float64(total) * 100
	}

	var ginCount int
	_ = s.repo.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM pg_indexes
		WHERE tablename = 'manuscripts' AND indexname = 'idx_manuscripts_search'`).Scan(&ginCount)
	st.GINIndex = ginCount > 0

	var trgCount int
	_ = s.repo.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM pg_trigger
		WHERE tgname = 'trg_manuscript_search_vector'`).Scan(&trgCount)
	st.Trigger = trgCount > 0

	switch {
	case !st.GINIndex || !st.Trigger:
		st.Health = "warning"
	case nullCount > 0:
		st.Health = "degraded"
	default:
		st.Health = "active"
	}
	return st, nil
}

func (s *Service) RebuildSearchVector(ctx context.Context) (int64, error) {
	res, err := s.repo.db.ExecContext(ctx, `
		UPDATE manuscripts
		SET search_vector = to_tsvector('zh_cn', COALESCE(title, '') || ' ' || COALESCE(description, ''))`)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
