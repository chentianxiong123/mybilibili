package portal

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"
)

type Entry struct {
	ID           int64      `json:"id"`
	Kind         string     `json:"kind"`
	Title        string     `json:"title"`
	Summary      string     `json:"summary"`
	Content      string     `json:"content"`
	CoverURL     string     `json:"coverUrl"`
	Category     string     `json:"category"`
	Tags         []string   `json:"tags"`
	ManuscriptID *int64     `json:"manuscriptId"`
	StartsAt     *time.Time `json:"startsAt"`
	EndsAt       *time.Time `json:"endsAt"`
	SortOrder    int        `json:"sortOrder"`
	Published    bool       `json:"published"`
	CreatedAt    time.Time  `json:"createdAt"`
	Joined       bool       `json:"joined"`
}

type Repository struct{ db *sql.DB }

func NewRepository(db *sql.DB) *Repository { return &Repository{db: db} }

func (s *Repository) List(ctx context.Context, kind string, admin, mine bool, uid int64, page, size int) ([]Entry, int, error) {
	const where = ` FROM portal_entries e WHERE e.kind=$1 AND ($2 OR e.published)
 AND ($2 OR e.kind <> 'course' OR e.manuscript_id IS NOT NULL)
 AND ($2 OR e.manuscript_id IS NULL OR EXISTS (SELECT 1 FROM manuscripts m WHERE m.id=e.manuscript_id AND m.status=3))
 AND (NOT $3 OR EXISTS (SELECT 1 FROM portal_activity_participants p WHERE p.entry_id=e.id AND p.user_id=$4))`
	var total int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*)`+where, kind, admin, mine, uid).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := s.db.QueryContext(ctx, `SELECT e.id,e.kind,e.title,e.summary,e.content,e.cover_url,e.category,e.tags,e.manuscript_id,e.starts_at,e.ends_at,e.sort_order,e.published,e.created_at,
 EXISTS (SELECT 1 FROM portal_activity_participants p WHERE p.entry_id=e.id AND p.user_id=$4)`+where+` ORDER BY e.sort_order,e.id DESC LIMIT $5 OFFSET $6`, kind, admin, mine, uid, size, (page-1)*size)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	entries := make([]Entry, 0)
	for rows.Next() {
		var e Entry
		var tags []byte
		if err = rows.Scan(&e.ID, &e.Kind, &e.Title, &e.Summary, &e.Content, &e.CoverURL, &e.Category, &tags, &e.ManuscriptID, &e.StartsAt, &e.EndsAt, &e.SortOrder, &e.Published, &e.CreatedAt, &e.Joined); err != nil {
			return nil, 0, err
		}
		if err = json.Unmarshal(tags, &e.Tags); err != nil {
			return nil, 0, err
		}
		if e.Tags == nil {
			e.Tags = []string{}
		}
		entries = append(entries, e)
	}
	return entries, total, rows.Err()
}

var ErrUnpublishedVideo = errors.New("关联稿件不存在或尚未发布")

func (s *Repository) Save(ctx context.Context, e *Entry) error {
	if e.ManuscriptID != nil {
		var exists bool
		if err := s.db.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM manuscripts WHERE id=$1 AND status=3)`, *e.ManuscriptID).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			return ErrUnpublishedVideo
		}
	}
	tags, err := json.Marshal(e.Tags)
	if err != nil {
		return err
	}
	if e.ID == 0 {
		return s.db.QueryRowContext(ctx, `INSERT INTO portal_entries (kind,title,summary,content,cover_url,category,tags,manuscript_id,starts_at,ends_at,sort_order,published) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12) RETURNING id`, e.Kind, e.Title, e.Summary, e.Content, e.CoverURL, e.Category, string(tags), e.ManuscriptID, e.StartsAt, e.EndsAt, e.SortOrder, e.Published).Scan(&e.ID)
	}
	result, err := s.db.ExecContext(ctx, `UPDATE portal_entries SET title=$2,summary=$3,content=$4,cover_url=$5,category=$6,tags=$7,manuscript_id=$8,starts_at=$9,ends_at=$10,sort_order=$11,published=$12,updated_at=NOW() WHERE id=$1 AND kind=$13`, e.ID, e.Title, e.Summary, e.Content, e.CoverURL, e.Category, string(tags), e.ManuscriptID, e.StartsAt, e.EndsAt, e.SortOrder, e.Published, e.Kind)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err == nil && n == 0 {
		return sql.ErrNoRows
	}
	return err
}

// The row lock serializes participation with editorial updates, so an archived
// or closed activity cannot acquire new participants during a concurrent save.
func (s *Repository) Participate(ctx context.Context, id, uid int64, join bool) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var published bool
	var start, end *time.Time
	err = tx.QueryRowContext(ctx, `SELECT published,starts_at,ends_at FROM portal_entries WHERE id=$1 AND kind='activity' FOR UPDATE`, id).Scan(&published, &start, &end)
	if err != nil {
		return err
	}
	if join {
		now := time.Now()
		if !published || (start != nil && now.Before(*start)) || (end != nil && !now.Before(*end)) {
			return ErrActivityClosed
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO portal_activity_participants(entry_id,user_id) VALUES ($1,$2) ON CONFLICT DO NOTHING`, id, uid)
	} else {
		_, err = tx.ExecContext(ctx, `DELETE FROM portal_activity_participants WHERE entry_id=$1 AND user_id=$2`, id, uid)
	}
	if err != nil {
		return err
	}
	return tx.Commit()
}

var ErrActivityClosed = errors.New("活动尚未开始、已结束或已下架")
