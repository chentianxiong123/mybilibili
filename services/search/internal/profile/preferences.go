package profile

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strconv"
	"time"
)

// Preferences 是推荐侧读取的画像快照。字段与 Profile 的 JSON 完全一致，
// 直接复用 Profile 可以避免两套字段名漂移。
type Preferences = Profile

// ReadPreferences 直接从 jsonb_documents 读取画像，供 search 服务的推荐链路使用。
//
// 这里没有注入 profile.Repository/DocumentStore：search 的 App 只持有 *sql.DB，
// 走同一张 PG JSONB 表（collection = user_profiles）即可，避免为一次读取改动
// 顶层装配代码。找不到画像返回 (nil, nil)，调用方按"无画像 → 热度回退"处理。
func ReadPreferences(ctx context.Context, db *sql.DB, userID int64) (*Preferences, error) {
	if db == nil || userID <= 0 {
		return nil, nil
	}
	var raw string
	err := db.QueryRowContext(ctx, `
		SELECT doc_json FROM jsonb_documents
		WHERE collection_name = 'user_profiles' AND doc_json->>'user_id' = $1
		ORDER BY created_at DESC LIMIT 1`, strconv.FormatInt(userID, 10)).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	p := &Preferences{}
	if err := json.Unmarshal([]byte(raw), &p); err != nil {
		return nil, err
	}
	p.UserID = userID
	// 读取时同样按时间衰减，保证长期不活跃用户的旧兴趣不会一直占据推荐位。
	applyDecay(p, time.Now())
	return p, nil
}
