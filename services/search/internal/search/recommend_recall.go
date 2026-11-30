package search

// 内容召回 + user-based 协同过滤（CF）的务实实现。
//
// 设计约束：
//   - 只用 PG SQL + database/sql，不引入向量库/新 Go 依赖；
//   - 所有召回都在 SQL 侧 LIMIT，单条 CF 查询最多看 top 200 个相似用户 × 近 30 天互动；
//   - 数据稀疏（相似用户 < 2 或候选 < 5）时降级：CF → 内容召回 → 热度；
//   - 多路结果按 manuscript_id 去重，最终分数 = 归一化召回分 + 0.5 × 归一化热度分。
//
// 复杂度（EXPLAIN 思路）：
//   - 内容召回：src 用 manuscripts 主键（Index Scan）；候选走 status/category 索引或
//     idx_manuscripts_search 的 Bitmap Index Scan；标签交集走 videos(manuscript_id) 与
//     video_tags(video_id,tag_id)；整体 O(候选集)，LIMIT 50 后返回。
//   - CF：target CTE 用 idx_user_interactions_user (user_id, interaction_type, created_at)；
//     peers 用 idx_user_interactions_target (target_type, target_id, interaction_type) 做
//     Hash Join；peers 强制 LIMIT 200，scores 按 (user_id) 再走一次 user 索引，候选 LIMIT 50。
//     最坏 O(200 × 每用户近 30 天互动数)，不会退化成全表 × 全表 JOIN。

import (
	"context"
	"database/sql"
	"fmt"
	"math"
	"sort"
	"strconv"
	"time"
)

// CF 降级阈值与性能上限。都走常量而非配置，避免稀疏数据下被误调成"看起来有推荐"。
const (
	cfMinSimilarUsers int64 = 2   // 相似用户至少 2 人才启用 CF（1 人等于单用户历史，噪声大）
	cfMinCandidates   int64 = 5   // 候选稿件至少 5 篇才启用 CF，不足回内容/热度
	cfPeerLimit       int64 = 200 // 参与计算的相似用户上限
	cfCandidateLimit  int64 = 50  // CF 候选上限（LIMIT 后再 JOIN 稿件详情）
	cfWindowDays            = 30  // 只取近 30 天互动，老数据不参与相似度
	maxRecallSize           = 50  // 单路召回池上限，与 API size 上限一致
)

// hotSelectColumns 是 HotRecommend / 各召回路径共用的 15 列投影。
const hotSelectColumns = `m.id, m.user_id, m.title, m.cover_url, m.view_count, m.like_count,
	                 m.comment_count, m.upload_time, m.duration_seconds,
	                 u.id, u.username, u.nickname, u.avatar, u.level,
	                 COALESCE(fv.is_vertical,0)`

const hotFromJoin = `FROM manuscripts m LEFT JOIN users u ON m.user_id = u.id
	          LEFT JOIN LATERAL (
	            SELECT v.is_vertical FROM videos v
	            WHERE v.manuscript_id = m.id
	            ORDER BY v.video_order ASC, v.id ASC LIMIT 1
	          ) fv ON true`

// interactionTypes / targetTypes 兼容两套历史大小写：000 转储里是大写，core 新写入是小写。
const interactionTypes = `'like','coin','collect','favorite','LIKE','COIN','COLLECT','FAVORITE'`
const interactionTargets = `'manuscript','MANUSCRIPT','video','VIDEO'`

// cfTargetCTE 既是"目标用户互动过的稿件"，也是 CF 的排除集。
const cfTargetCTE = `WITH target AS (
		SELECT DISTINCT target_id FROM user_interactions
		WHERE user_id = $1
		  AND target_type IN (` + interactionTargets + `)
		  AND interaction_type IN (` + interactionTypes + `)
		  AND created_at >= CURRENT_TIMESTAMP - INTERVAL '30 days'
	)`

// CountSimilarUsers 统计近 30 天与目标用户有共同稿件互动的其它用户数。
// 只看交集用户数，不排序也不 LIMIT，保证阈值判断准确；热点用户由 RecommendCollaborative 的
// peer LIMIT 200 兜底。索引：idx_user_interactions_user / idx_user_interactions_target。
func (r *Repository) CountSimilarUsers(ctx context.Context, userID int64) (int64, error) {
	query := cfTargetCTE + `
		SELECT COUNT(DISTINCT ui.user_id)
		FROM user_interactions ui
		JOIN target t ON t.target_id = ui.target_id
		WHERE ui.user_id <> $1
		  AND ui.target_type IN (` + interactionTargets + `)
		  AND ui.interaction_type IN (` + interactionTypes + `)
		  AND ui.created_at >= CURRENT_TIMESTAMP - INTERVAL '30 days'`
	var n int64
	err := r.db.QueryRowContext(ctx, query, userID).Scan(&n)
	return n, err
}

// RecommendCollaborative 取"相似用户喜欢、目标用户没互动过"的稿件。
// 得分 = Σ(该相似用户与目标用户的互动稿件交集数 × 互动权重)，权重 like=1/coin=2/collect=3。
// excludeManuscriptID 用于 related/content 排除源稿件（0 表示不排除）。
func (r *Repository) RecommendCollaborative(ctx context.Context, userID, excludeManuscriptID int64, size int64) ([]map[string]interface{}, error) {
	query := cfTargetCTE + `,
		peers AS (
			SELECT ui.user_id, COUNT(DISTINCT ui.target_id) AS overlap
			FROM user_interactions ui
			JOIN target t ON t.target_id = ui.target_id
			WHERE ui.user_id <> $1
			  AND ui.target_type IN (` + interactionTargets + `)
			  AND ui.interaction_type IN (` + interactionTypes + `)
			  AND ui.created_at >= CURRENT_TIMESTAMP - INTERVAL '30 days'
			GROUP BY ui.user_id
			ORDER BY overlap DESC, ui.user_id ASC
			LIMIT $2
		),
		scores AS (
			SELECT ui.target_id AS mid,
			       SUM(p.overlap * CASE lower(ui.interaction_type)
			           WHEN 'like' THEN 1 WHEN 'coin' THEN 2
			           WHEN 'collect' THEN 3 WHEN 'favorite' THEN 3 ELSE 1 END) AS cf_score,
			       COUNT(DISTINCT ui.user_id) AS peer_hits
			FROM peers p
			JOIN user_interactions ui ON ui.user_id = p.user_id
			WHERE ui.target_type IN (` + interactionTargets + `)
			  AND ui.interaction_type IN (` + interactionTypes + `)
			  AND ui.created_at >= CURRENT_TIMESTAMP - INTERVAL '30 days'
			  AND ui.target_id NOT IN (SELECT target_id FROM target)
			  AND ui.target_id <> $3
			GROUP BY ui.target_id
			ORDER BY cf_score DESC, peer_hits DESC
			LIMIT $4
		)
		SELECT ` + hotSelectColumns + `, s.cf_score::float8 AS recall_score
		` + hotFromJoin + `
		JOIN scores s ON s.mid = m.id
		WHERE m.status = 3
		ORDER BY s.cf_score DESC, m.view_count DESC, m.upload_time DESC
		LIMIT $5`
	rows, err := r.db.QueryContext(ctx, query, userID, cfPeerLimit, excludeManuscriptID, cfCandidateLimit, size)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanScoredHotRows(rows)
}

// RecommendContent 基于稿件自身特征做内容召回：同分类 + 标题全文相似 + 共享标签。
// 用已有的 zhparser search_vector（无向量库），src 取不到时 plainto_tsquery 为 NULL，
// WHERE 三条分支全 false → 空结果，调用方回热度。
func (r *Repository) RecommendContent(ctx context.Context, manuscriptID int64, size int64) ([]map[string]interface{}, error) {
	query := `WITH src AS (
			SELECT category_id, title FROM manuscripts WHERE id = $1
		),
		src_tags AS (
			SELECT DISTINCT t.name FROM videos v
			JOIN video_tags vt ON vt.video_id = v.id
			JOIN tags t ON t.id = vt.tag_id
			WHERE v.manuscript_id = $1
		)
		SELECT ` + hotSelectColumns + `, (
			(CASE WHEN m.category_id = (SELECT category_id FROM src) THEN 1.0 ELSE 0.0 END)
			+ 0.5 * ts_rank_cd(
			    COALESCE(m.search_vector, to_tsvector('simple', COALESCE(m.title,''))),
			    plainto_tsquery('zh_cn', (SELECT title FROM src)))
			+ 0.25 * (SELECT COUNT(*) FROM tags t2
			          JOIN video_tags vt2 ON vt2.tag_id = t2.id
			          JOIN videos v2 ON v2.id = vt2.video_id
			          WHERE v2.manuscript_id = m.id
			            AND t2.name IN (SELECT name FROM src_tags))
		)::float8 AS recall_score
		` + hotFromJoin + `
		WHERE m.status = 3 AND m.id <> $1
		  AND (
		    m.category_id = (SELECT category_id FROM src)
		    OR COALESCE(m.search_vector, to_tsvector('simple', COALESCE(m.title,'')))
		       @@ plainto_tsquery('zh_cn', (SELECT title FROM src))
		    OR EXISTS (
		      SELECT 1 FROM videos v3
		      JOIN video_tags vt3 ON vt3.video_id = v3.id
		      JOIN tags t3 ON t3.id = vt3.tag_id
		      WHERE v3.manuscript_id = m.id AND t3.name IN (SELECT name FROM src_tags)
		    )
		  )
		ORDER BY recall_score DESC, m.view_count DESC, m.upload_time DESC
		LIMIT $2`
	rows, err := r.db.QueryContext(ctx, query, manuscriptID, size)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanScoredHotRows(rows)
}

// HotRecommend 是热度回退的 repo 版本，size 用 int64，避免调用方再做 int64→int32 转换
// （G115）。Service.HotRecommend 保留 int32 签名以兼容既有调用方。
func (r *Repository) HotRecommend(ctx context.Context, categoryID, size int64) ([]map[string]interface{}, error) {
	query := `SELECT ` + hotSelectColumns + ` ` + hotFromJoin + ` WHERE m.status = 3`
	var args []interface{}
	if categoryID > 0 {
		query += ` AND m.category_id = $1`
		args = append(args, categoryID)
	}
	query += fmt.Sprintf(` ORDER BY m.view_count DESC, m.like_count DESC LIMIT $%d`, len(args)+1)
	args = append(args, size)
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanHotRows(rows)
}

// scanScoredHotRows 比 scanHotRows 多读一列 recall_score，写入内部键 "_recall_score"，
// 该键在最终返回给客户端前会被 mergeAndRank 删除。
func scanScoredHotRows(rows *sql.Rows) ([]map[string]interface{}, error) {
	var out []map[string]interface{}
	for rows.Next() {
		var id, userID, views, likes, comments, durSec, isVertical int64
		var title, cover string
		var created time.Time
		var uid, ulevel int64
		var uname, unick, uavatar string
		var score float64
		if err := rows.Scan(&id, &userID, &title, &cover, &views, &likes, &comments, &created, &durSec,
			&uid, &uname, &unick, &uavatar, &ulevel, &isVertical, &score); err != nil {
			return nil, err
		}
		out = append(out, hotItem(id, userID, views, likes, comments, durSec, isVertical,
			title, cover, created, uid, ulevel, uname, unick, uavatar, score))
	}
	return out, nil
}

// hotItem 把热度/召回共用的 15 列投影映射为响应 map。
func hotItem(id, userID, views, likes, comments, durSec, isVertical int64,
	title, cover string, created time.Time,
	uid, ulevel int64, uname, unick, uavatar string, score float64) map[string]interface{} {
	uploader := map[string]interface{}{
		"id": uid, "name": unick, "username": uname, "nickname": unick,
		"avatar": uavatar, "level": ulevel,
	}
	hours := durSec / 3600
	mins := (durSec % 3600) / 60
	secs := durSec % 60
	var duration string
	if hours > 0 {
		duration = fmt.Sprintf("%d:%02d:%02d", hours, mins, secs)
	} else {
		duration = fmt.Sprintf("%d:%02d", mins, secs)
	}
	return map[string]interface{}{
		"manuscript_id": id, "user_id": userID, "title": title,
		"cover_url": cover, "view_count": views, "like_count": likes,
		"comment_count": comments,
		"created_at":    created.Format("2006-01-02 15:04:05"),
		"duration":      duration, "duration_seconds": durSec,
		"is_vertical":   isVertical,
		"uploader":      uploader,
		"_recall_score": score,
	}
}

// Content 是新接口 /api/v1/recommend/content/{id} 的服务入口：
// 内容召回 →（登录且样本足够）CF → 去重混合 → 热度兜底。
func (s *Service) Content(ctx context.Context, userID, manuscriptID int64, size int) ([]map[string]interface{}, error) {
	params := s.recommendParams(ctx)
	return s.hybridRecall(ctx, userID, manuscriptID, size, params)
}

// RelatedForUser 是 related 的登录态版本：在内容召回基础上补 CF。
// 匿名请求仍走 Service.Related 的单条 SQL，避免为每次浏览增加额外查询。
func (s *Service) RelatedForUser(ctx context.Context, userID, manuscriptID int64, size int) ([]map[string]interface{}, error) {
	params := s.recommendParams(ctx)
	return s.hybridRecall(ctx, userID, manuscriptID, size, params)
}

func (s *Service) recommendParams(ctx context.Context) recommendParams {
	raw, _ := s.repo.GetRecommendConfig(ctx) // 无配置行 → 用默认值
	return parseRecommendParams(raw)
}

// hybridRecall 实现降级链：内容召回 → CF → 热度。任一路出错都只丢弃该路，不把整个请求打挂。
func (s *Service) hybridRecall(ctx context.Context, userID, sourceID int64, size int, params recommendParams) ([]map[string]interface{}, error) {
	pool := candidatePoolSize(size, params.CandidateMultiplier)
	var groups [][]map[string]interface{}

	if sourceID > 0 {
		contentRows, err := s.repo.RecommendContent(ctx, sourceID, int64(pool))
		if err == nil && len(contentRows) > 0 {
			groups = append(groups, contentRows)
		}
	}
	if userID > 0 {
		similar, err := s.repo.CountSimilarUsers(ctx, userID)
		if err == nil && similar >= cfMinSimilarUsers {
			cfSize := pool
			if int64(cfSize) < cfMinCandidates {
				cfSize = int(cfMinCandidates) // 必须取够才能判断"候选 ≥5"
			}
			cfRows, err := s.repo.RecommendCollaborative(ctx, userID, sourceID, int64(cfSize))
			if err == nil && int64(len(cfRows)) >= cfMinCandidates {
				groups = append(groups, cfRows)
			}
		}
	}
	if len(groups) == 0 {
		return s.repo.HotRecommend(ctx, 0, int64(size))
	}
	return rankAndTrim(mergeRecallGroups(groups...), size, params.ShuffleWindowSize), nil
}

// candidatePoolSize 把 size × candidateMultiplier 钳制到 [size, 50]，
// 防止配置误填 1000 时把 DB 拉爆。
func candidatePoolSize(size, multiplier int) int {
	if multiplier <= 0 {
		multiplier = 1
	}
	if multiplier > maxRecallSize {
		multiplier = maxRecallSize
	}
	pool := size
	if size <= 0 {
		size, pool = 1, 1
	}
	if bigger := size * multiplier; bigger > pool {
		pool = bigger
	}
	if pool > maxRecallSize {
		pool = maxRecallSize
	}
	return pool
}

// mergeRecallGroups 先按 manuscript_id 去重（先出现的召回源优先），
// 再对每路召回分做组内归一化，热度分用 log1p(播放/点赞/评论) 在所有候选内归一化：
//
//	final = recallNorm + 0.5 × heatNorm
//
// 这样热门但低召回的内容仍有基础分，避免只推冷门低质稿件。
func mergeRecallGroups(groups ...[]map[string]interface{}) []map[string]interface{} {
	type candidate struct {
		data   map[string]interface{}
		recall float64
		heat   float64
	}
	seen := make(map[int64]bool)
	merged := make([]candidate, 0)
	maxHeat := 0.0
	for _, group := range groups {
		groupMax := 0.0
		for _, item := range group {
			if s := toFloat(item["_recall_score"]); s > groupMax {
				groupMax = s
			}
		}
		for _, item := range group {
			id := manuscriptIDOf(item)
			if id <= 0 || seen[id] {
				continue
			}
			seen[id] = true
			c := candidate{data: item}
			if groupMax > 0 {
				c.recall = toFloat(item["_recall_score"]) / groupMax
			}
			c.heat = heatScore(item)
			if c.heat > maxHeat {
				maxHeat = c.heat
			}
			merged = append(merged, c)
		}
	}
	if maxHeat > 0 {
		for i := range merged {
			merged[i].heat /= maxHeat
		}
	}
	sort.SliceStable(merged, func(i, j int) bool {
		si := merged[i].recall + 0.5*merged[i].heat
		sj := merged[j].recall + 0.5*merged[j].heat
		if si != sj {
			return si > sj
		}
		return manuscriptIDOf(merged[i].data) < manuscriptIDOf(merged[j].data)
	})
	out := make([]map[string]interface{}, 0, len(merged))
	for _, c := range merged {
		delete(c.data, "_recall_score") // 内部字段不出响应
		out = append(out, c.data)
	}
	return out
}

// rankAndTrim 截断到 size，并按 shuffleWindowSize 在窗口内做确定性轮转
// （按稿件 ID 取模，不用随机数，结果可复现、可测试）。0 表示关闭。
func rankAndTrim(list []map[string]interface{}, size, shuffleWindowSize int) []map[string]interface{} {
	if size < 1 {
		size = 1
	}
	if size > maxRecallSize {
		size = maxRecallSize
	}
	if len(list) > size {
		list = list[:size]
	}
	if shuffleWindowSize > 1 {
		for start := 0; start < len(list); start += shuffleWindowSize {
			end := start + shuffleWindowSize
			if end > len(list) {
				end = len(list)
			}
			n := end - start
			if n < 2 {
				continue
			}
			shift := int(manuscriptIDOf(list[start]) % int64(n))
			if shift <= 0 {
				continue
			}
			window := append([]map[string]interface{}(nil), list[start:end]...)
			for i := 0; i < n; i++ {
				list[start+i] = window[(i+shift)%n]
			}
		}
	}
	return list
}

func manuscriptIDOf(item map[string]interface{}) int64 {
	for _, key := range []string{"manuscript_id", "id"} {
		if v, ok := item[key]; ok {
			switch n := v.(type) {
			case int64:
				return n
			case int32:
				return int64(n)
			case int:
				return int64(n)
			case float64:
				return int64(n)
			case string:
				id, _ := strconv.ParseInt(n, 10, 64)
				return id
			}
		}
	}
	return 0
}

func toFloat(v interface{}) float64 {
	switch n := v.(type) {
	case float64:
		return n
	case float32:
		return float64(n)
	case int64:
		return float64(n)
	case int32:
		return float64(n)
	case int:
		return float64(n)
	case []byte:
		f, _ := strconv.ParseFloat(string(n), 64)
		return f
	case string:
		f, _ := strconv.ParseFloat(n, 64)
		return f
	}
	return 0
}

func heatScore(item map[string]interface{}) float64 {
	return math.Log1p(toFloat(item["view_count"])) +
		2*math.Log1p(toFloat(item["like_count"])) +
		3*math.Log1p(toFloat(item["comment_count"]))
}
