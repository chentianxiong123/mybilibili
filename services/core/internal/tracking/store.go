package tracking

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
)

// Store 负责埋点批量落库与运营统计查询。
//
// 批量 INSERT 的 VALUES 个数随批大小变化，因此按当批行数动态生成占位符，
// 用 prepared statement 一次提交整批（不是逐条 Exec），语句在请求结束时关闭。
type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

const insertColumns = `(event, page, target, props, user_id, session_id, ip, user_agent, occurred_at)`

// Insert 用一条多 VALUES 的 INSERT 写入整批事件（全部值走占位符参数）。
func (s *Store) Insert(ctx context.Context, events []Event) error {
	if len(events) == 0 {
		return nil
	}
	if len(events) > MaxBatchSize {
		return fmt.Errorf("batch too large: %d", len(events))
	}
	stmt, err := s.db.PrepareContext(ctx, buildInsertSQL(len(events)))
	if err != nil {
		return err
	}
	defer func() { _ = stmt.Close() }()

	args := make([]any, 0, len(events)*9)
	for _, e := range events {
		props := string(e.Props)
		if props == "" {
			props = `{}`
		}
		args = append(args,
			e.Event, e.Page, e.Target, props, e.UserID,
			e.SessionID, e.IP, e.UserAgent, e.occurred,
		)
	}
	_, err = stmt.ExecContext(ctx, args...)
	return err
}

// buildInsertSQL 只拼接占位符编号（$N），用户输入全部走参数化 args。
func buildInsertSQL(rows int) string {
	var q strings.Builder
	q.WriteString(`INSERT INTO user_events `)
	q.WriteString(insertColumns)
	q.WriteString(` VALUES `)
	n := 0
	for i := range rows {
		if i > 0 {
			q.WriteString(`, `)
		}
		q.WriteByte('(')
		for j := range 9 {
			if j > 0 {
				q.WriteString(`, `)
			}
			n++
			fmt.Fprintf(&q, "$%d", n)
		}
		q.WriteByte(')')
	}
	return q.String()
}

// StatsRow 是按 event + page 聚合的一行。
type StatsRow struct {
	Event string `json:"event"`
	Page  string `json:"page"`
	Count int64  `json:"count"`
}

// Stats 查询近 days 天按事件类型/页面分组的真实统计（走 occurred_at 分区裁剪）。
func (s *Store) Stats(ctx context.Context, days int) ([]StatsRow, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT event, page, COUNT(*) FROM user_events
		 WHERE occurred_at >= NOW() - ($1 * INTERVAL '1 day')
		 GROUP BY event, page ORDER BY COUNT(*) DESC LIMIT 100`, days)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]StatsRow, 0)
	for rows.Next() {
		var row StatsRow
		if err := rows.Scan(&row.Event, &row.Page, &row.Count); err != nil {
			return nil, err
		}
		out = append(out, row)
	}
	return out, rows.Err()
}
