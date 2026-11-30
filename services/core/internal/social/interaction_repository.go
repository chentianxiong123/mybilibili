package social

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	pb "mybilibili/pkg/pb"
)

type InteractionRepository struct {
	db *sql.DB
}

func NewInteractionRepository(db *sql.DB) *InteractionRepository {
	return &InteractionRepository{db: db}
}

func (r *InteractionRepository) HasInteraction(ctx context.Context, userID int64, targetType, interactionType string, targetID int64) (bool, error) {
	var count int
	err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM user_interactions WHERE user_id = $1 AND target_type = $2 AND target_id = $3 AND interaction_type = $4`,
		userID, targetType, targetID, interactionType).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *InteractionRepository) AddInteraction(ctx context.Context, userID int64, targetType, interactionType string, targetID int64) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO user_interactions (user_id, target_type, target_id, interaction_type) VALUES ($1, $2, $3, $4)
		 ON CONFLICT (user_id, target_type, target_id, interaction_type) DO NOTHING`,
		userID, targetType, targetID, interactionType)
	return err
}

func (r *InteractionRepository) RemoveInteraction(ctx context.Context, userID int64, targetType, interactionType string, targetID int64) error {
	_, err := r.db.ExecContext(ctx,
		`DELETE FROM user_interactions WHERE user_id = $1 AND target_type = $2 AND target_id = $3 AND interaction_type = $4`,
		userID, targetType, targetID, interactionType)
	return err
}

func (r *InteractionRepository) CountInteraction(ctx context.Context, targetType, interactionType string, targetID int64) (int32, error) {
	var count int32
	err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM user_interactions WHERE target_type = $1 AND target_id = $2 AND interaction_type = $3`,
		targetType, targetID, interactionType).Scan(&count)
	if err != nil {
		return 0, err
	}
	return count, nil
}

func (r *InteractionRepository) GetInteractionIDs(ctx context.Context, userID int64, targetType, interactionType string) ([]int64, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT target_id FROM user_interactions WHERE user_id = $1 AND target_type = $2 AND interaction_type = $3 ORDER BY created_at DESC`,
		userID, targetType, interactionType)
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
	return ids, nil
}

func (r *InteractionRepository) UpsertWatchHistory(ctx context.Context, userID, manuscriptID int64, progressSeconds int32) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO watch_history (user_id, manuscript_id, progress_seconds, watched_at)
		 VALUES ($1, $2, $3, NOW())
		 ON CONFLICT (user_id, manuscript_id) DO UPDATE SET progress_seconds = $3, watched_at = NOW()`,
		userID, manuscriptID, progressSeconds)
	return err
}

func (r *InteractionRepository) GetWatchHistory(ctx context.Context, userID int64, page, pageSize int32) ([]*pb.WatchHistoryItem, error) {
	if page < 1 {
		page = 1
	}
	if page > 1_000_000 {
		page = 1_000_000
	} // FINDING-012: 防 int32 溢出
	offset := (page - 1) * pageSize
	rows, err := r.db.QueryContext(ctx,
		`SELECT m.id, m.title, m.cover_url, wh.progress_seconds, m.duration_seconds, wh.watched_at
		 FROM watch_history wh INNER JOIN manuscripts m ON m.id = wh.manuscript_id
		 WHERE wh.user_id = $1 ORDER BY wh.watched_at DESC LIMIT $2 OFFSET $3`,
		userID, pageSize, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []*pb.WatchHistoryItem
	for rows.Next() {
		item := &pb.WatchHistoryItem{}
		var watchedAt time.Time
		if err := rows.Scan(&item.ManuscriptId, &item.Title, &item.CoverUrl, &item.ProgressSeconds, &item.DurationSeconds, &watchedAt); err != nil {
			return nil, err
		}
		item.WatchedAt = watchedAt.UTC().Format(time.RFC3339)
		items = append(items, item)
	}
	return items, nil
}

func (r *InteractionRepository) ClearWatchHistory(ctx context.Context, userID int64) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM watch_history WHERE user_id = $1`, userID)
	return err
}

func (r *InteractionRepository) GetManuscriptTitle(ctx context.Context, id int64) (string, error) {
	var title string
	err := r.db.QueryRowContext(ctx, `SELECT title FROM manuscripts WHERE id = $1`, id).Scan(&title)
	return title, err
}

// manuscriptCountFields 是 manuscripts 上可安全自增/递减/读取的计数列 allowlist，
// 防动态列名拼接（FINDING-062：当前调用方传硬编码字面量不可利用，但任何未来
// 调用方转发用户输入 → 完整 SQLi）。
var manuscriptCountFields = map[string]bool{
	"like_count": true, "coin_count": true, "collect_count": true, "share_count": true, "view_count": true,
}

func checkManuscriptCountField(field string) error {
	if !manuscriptCountFields[field] {
		return fmt.Errorf("unsupported manuscript count field: %q", field)
	}
	return nil
}

func (r *InteractionRepository) IncrementManuscriptCount(ctx context.Context, field string, manuscriptID int64) error {
	if err := checkManuscriptCountField(field); err != nil {
		return err
	}
	_, err := r.db.ExecContext(ctx, `UPDATE manuscripts SET `+field+` = `+field+` + 1 WHERE id = $1`, manuscriptID)
	return err
}

func (r *InteractionRepository) DecrementManuscriptCount(ctx context.Context, field string, manuscriptID int64) error {
	if err := checkManuscriptCountField(field); err != nil {
		return err
	}
	_, err := r.db.ExecContext(ctx, `UPDATE manuscripts SET `+field+` = GREATEST(`+field+` - 1, 0) WHERE id = $1`, manuscriptID)
	return err
}

// GetManuscriptCount 读 manuscripts 表上的展示计数（like_count/coin_count/...）。
//
// 点赞/取消点赞的响应必须回这个数，而不是 user_interactions 的行数：
// 页面卡片、详情、推荐列表展示的都是它，两边口径不一致会让用户点一下赞
// 看到的数字发生跳变。
func (r *InteractionRepository) GetManuscriptCount(ctx context.Context, field string, manuscriptID int64) (int32, error) {
	if err := checkManuscriptCountField(field); err != nil {
		return 0, err
	}
	var count int32
	err := r.db.QueryRowContext(ctx,
		`SELECT `+field+` FROM manuscripts WHERE id = $1`, manuscriptID).Scan(&count)
	if err != nil {
		return 0, err
	}
	return count, nil
}

func (r *InteractionRepository) GetUserCoinCount(ctx context.Context, userID int64) (int64, error) {
	var count int64
	err := r.db.QueryRowContext(ctx, `SELECT coin_count FROM users WHERE id = $1`, userID).Scan(&count)
	return count, err
}

func (r *InteractionRepository) DeductCoin(ctx context.Context, userID int64) error {
	// FINDING-063 修复：检查 RowsAffected——coin_count<=0 时扣减失败应报错而非静默成功
	// （此前不查 RowsAffected，并发/余额不足时稿件计数已增但币未扣 → 通货膨胀）。
	res, err := r.db.ExecContext(ctx, `UPDATE users SET coin_count = coin_count - 1 WHERE id = $1 AND coin_count > 0`, userID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("insufficient coins for user %d", userID)
	}
	return nil
}

// CoinManuscriptAtomic 在一个事务内完成投币：原子扣减用户余额、记录互动、递增稿件计数。
// 任一步失败全部回滚，杜绝"计数已增但币未扣"的资金不一致。
// 返回扣减后的用户余额。
func (r *InteractionRepository) CoinManuscriptAtomic(ctx context.Context, userID, manuscriptID int64, coins int) (int64, error) {
	if coins <= 0 {
		coins = 1
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()

	// 条件扣减 + RETURNING：一条语句完成"检查余额 + 扣减"，无 TOCTOU 竞态。
	var balance int64
	err = tx.QueryRowContext(ctx,
		`UPDATE users SET coin_count = coin_count - $1 WHERE id = $2 AND coin_count >= $1 RETURNING coin_count`,
		coins, userID).Scan(&balance)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, fmt.Errorf("insufficient coins for user %d", userID)
		}
		return 0, err
	}

	if _, err = tx.ExecContext(ctx,
		`INSERT INTO user_interactions (user_id, target_type, target_id, interaction_type, coin_count)
		 VALUES ($1, 'MANUSCRIPT', $2, 'COIN', $3)
		 ON CONFLICT (user_id, target_type, target_id, interaction_type)
		 DO UPDATE SET coin_count = user_interactions.coin_count + EXCLUDED.coin_count`,
		userID, manuscriptID, coins); err != nil {
		return 0, err
	}
	if _, err = tx.ExecContext(ctx,
		`UPDATE manuscripts SET coin_count = coin_count + $1 WHERE id = $2`, coins, manuscriptID); err != nil {
		return 0, err
	}
	if err = tx.Commit(); err != nil {
		return 0, err
	}
	return balance, nil
}
