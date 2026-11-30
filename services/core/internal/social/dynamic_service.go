package social

import (
	"context"
	"database/sql"
	"time"
)

type DynamicService struct {
	repo *DynamicRepository
}

func NewDynamicService(repo *DynamicRepository) *DynamicService {
	return &DynamicService{repo: repo}
}

func (s *DynamicService) Publish(ctx context.Context, userID int64, content string, dynamicType int32, imageURL string, refManuscriptID int64) (*Dynamic, error) {
	d := &Dynamic{UserID: userID, Content: content, DynamicType: dynamicType, ImageURL: imageURL, RefManuscriptID: refManuscriptID}
	id, err := s.repo.Create(ctx, d)
	if err != nil {
		return nil, err
	}
	return s.repo.GetByID(ctx, id)
}

func (s *DynamicService) GetByID(ctx context.Context, id int64) (*Dynamic, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *DynamicService) ListByUser(ctx context.Context, userID int64, page, limit int32) ([]*Dynamic, error) {
	return s.repo.ListByUser(ctx, userID, page, limit)
}

func (s *DynamicService) ListFollowing(ctx context.Context, userID int64, filterUserID int64, page, limit int32) ([]*Dynamic, error) {
	return s.repo.ListFollowing(ctx, userID, filterUserID, page, limit)
}

func (s *DynamicService) ListAll(ctx context.Context, page, limit int32) ([]*Dynamic, error) {
	return s.repo.ListAll(ctx, page, limit)
}

func (s *DynamicService) Delete(ctx context.Context, id, userID int64) error {
	return s.repo.Delete(ctx, id, userID)
}

func (s *DynamicService) Like(ctx context.Context, id, userID int64) error {
	return s.repo.IncrLikeCount(ctx, id, 1)
}

func (s *DynamicService) Unlike(ctx context.Context, id, userID int64) error {
	return s.repo.IncrLikeCount(ctx, id, -1)
}

func (s *DynamicService) ShareDynamic(ctx context.Context, id, userID int64) error {
	return s.repo.IncrShareCount(ctx, id, 1)
}

func (s *DynamicService) IsLiked(ctx context.Context, dynamicID, userID int64) (bool, error) {
	return s.repo.IsLiked(ctx, dynamicID, userID)
}

func (s *DynamicService) IncrCommentCount(ctx context.Context, id int64, delta int) error {
	return s.repo.IncrCommentCount(ctx, id, delta)
}

func (s *DynamicService) AddComment(ctx context.Context, dynamicID, userID int64, content string, parentID, replyUserID int64) (*DynamicComment, error) {
	dc := &DynamicComment{DynamicID: dynamicID, UserID: userID, Content: content, ParentID: parentID, ReplyUserID: replyUserID}
	_, err := s.repo.CreateComment(ctx, dc)
	if err != nil {
		return nil, err
	}
	_ = s.repo.IncrCommentCount(ctx, dynamicID, 1)
	return dc, nil
}

func (s *DynamicService) ListComments(ctx context.Context, dynamicID int64, page, limit int32, sort string) ([]*DynamicComment, error) {
	return s.repo.ListComments(ctx, dynamicID, page, limit, sort)
}

func (s *DynamicService) ListReplies(ctx context.Context, commentID int64, page, limit int32) ([]*DynamicComment, error) {
	return s.repo.ListReplies(ctx, commentID, page, limit)
}

type CollectionRepository struct {
	db *sql.DB
}

func NewCollectionRepository(db *sql.DB) *CollectionRepository {
	return &CollectionRepository{db: db}
}

func (r *CollectionRepository) Create(ctx context.Context, userID int64, title, desc, cover string, status int32) (int64, error) {
	var id int64
	err := r.db.QueryRowContext(ctx,
		`INSERT INTO manuscript_collections (title, description, cover_url, user_id, status) VALUES ($1,$2,$3,$4,$5) RETURNING id`,
		title, desc, cover, userID, status).Scan(&id)
	return id, err
}

func (r *CollectionRepository) GetByID(ctx context.Context, id int64) (map[string]interface{}, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT id, title, description, cover_url, user_id, manuscript_count, view_count, status, created_at, updated_at
		 FROM manuscript_collections WHERE id = $1`, id)
	return scanCollection(row)
}

func (r *CollectionRepository) ListByUser(ctx context.Context, userID int64) ([]map[string]interface{}, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, title, description, cover_url, user_id, manuscript_count, view_count, status, created_at, updated_at
		 FROM manuscript_collections WHERE user_id = $1 ORDER BY updated_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanCollections(rows)
}

func (r *CollectionRepository) Update(ctx context.Context, id, userID int64, title, desc string, status int32) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE manuscript_collections SET title=$1, description=$2, status=$3, updated_at=NOW() WHERE id=$4 AND user_id=$5`,
		title, desc, status, id, userID)
	return err
}

func (r *CollectionRepository) Delete(ctx context.Context, id, userID int64) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM manuscript_collections WHERE id=$1 AND user_id=$2`, id, userID)
	return err
}

func (r *CollectionRepository) AddManuscript(ctx context.Context, collectionID, manuscriptID int64, order int) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO manuscript_collection_relations (manuscript_id, collection_id, collection_order) VALUES ($1,$2,$3) ON CONFLICT DO NOTHING`,
		manuscriptID, collectionID, order)
	if err != nil {
		return err
	}
	_, err = r.db.ExecContext(ctx,
		`UPDATE manuscript_collections SET manuscript_count = (SELECT COUNT(*) FROM manuscript_collection_relations WHERE collection_id = $1) WHERE id = $1`,
		collectionID)
	return err
}

func (r *CollectionRepository) RemoveManuscript(ctx context.Context, collectionID, manuscriptID int64) error {
	_, err := r.db.ExecContext(ctx,
		`DELETE FROM manuscript_collection_relations WHERE collection_id=$1 AND manuscript_id=$2`,
		collectionID, manuscriptID)
	if err != nil {
		return err
	}
	_, err = r.db.ExecContext(ctx,
		`UPDATE manuscript_collections SET manuscript_count = (SELECT COUNT(*) FROM manuscript_collection_relations WHERE collection_id = $1) WHERE id = $1`,
		collectionID)
	return err
}

func (r *CollectionRepository) ListManuscripts(ctx context.Context, collectionID int64, page, limit int32) ([]int64, error) {
	if page < 1 {
		page = 1
	}
	if page > 1_000_000 {
		page = 1_000_000
	} // FINDING-012: 防 int32 溢出
	offset := (page - 1) * limit
	rows, err := r.db.QueryContext(ctx,
		`SELECT manuscript_id FROM manuscript_collection_relations WHERE collection_id = $1 ORDER BY collection_order LIMIT $2 OFFSET $3`,
		collectionID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []int64
	for rows.Next() {
		var id int64
		rows.Scan(&id)
		ids = append(ids, id)
	}
	return ids, nil
}

// ListManuscriptsDetail JOIN manuscripts 返回完整稿件对象（供前端渲染）。
func (r *CollectionRepository) ListManuscriptsDetail(ctx context.Context, collectionID int64, page, limit int32) ([]map[string]interface{}, int64, error) {
	if page < 1 {
		page = 1
	}
	if page > 1_000_000 {
		page = 1_000_000
	} // FINDING-012: 防 int32 溢出
	offset := (page - 1) * limit
	rows, err := r.db.QueryContext(ctx,
		`SELECT m.id, COALESCE(m.title,''), COALESCE(m.cover_url,''), COALESCE(m.view_count,0),
		        COALESCE(m.upload_time, NOW()), COALESCE(m.duration,''), m.user_id, COALESCE(m.status,0)
		 FROM manuscript_collection_relations cr
		 JOIN manuscripts m ON m.id = cr.manuscript_id
		 WHERE cr.collection_id = $1 ORDER BY cr.collection_order LIMIT $2 OFFSET $3`,
		collectionID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var list []map[string]interface{}
	for rows.Next() {
		var id, userID, viewCount, status int64
		var title, cover, duration string
		var uploadTime time.Time
		if err := rows.Scan(&id, &title, &cover, &viewCount, &uploadTime, &duration, &userID, &status); err != nil {
			continue
		}
		list = append(list, map[string]interface{}{
			"id":          id,
			"title":       title,
			"cover_url":   cover,
			"view_count":  viewCount,
			"upload_time": uploadTime,
			"created_at":  uploadTime,
			"duration":    duration,
			"user_id":     userID,
			"status":      status,
		})
	}
	var total int64
	r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM manuscript_collection_relations WHERE collection_id = $1`, collectionID).Scan(&total)
	return list, total, nil
}

func scanCollection(row interface {
	Scan(dest ...interface{}) error
}) (map[string]interface{}, error) {
	var id, userID int64
	var title string
	var desc, cover sql.NullString
	var manuscriptCount, viewCount, status sql.NullInt64
	var createdAt, updatedAt sql.NullTime
	err := row.Scan(&id, &title, &desc, &cover, &userID, &manuscriptCount, &viewCount, &status, &createdAt, &updatedAt)
	if err != nil {
		return nil, err
	}
	createdStr, _ := createdAt.Value()
	updatedStr, _ := updatedAt.Value()
	return map[string]interface{}{
		"id": id, "title": title, "description": desc.String, "cover_url": cover.String,
		"user_id": userID, "manuscript_count": manuscriptCount.Int64, "view_count": viewCount.Int64,
		"status": status.Int64, "created_at": createdStr, "updated_at": updatedStr,
	}, nil
}

func scanCollections(rows *sql.Rows) ([]map[string]interface{}, error) {
	var list []map[string]interface{}
	for rows.Next() {
		m, err := scanCollection(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, m)
	}
	return list, nil
}

type CollectionService struct {
	repo *CollectionRepository
}

func NewCollectionService(repo *CollectionRepository) *CollectionService {
	return &CollectionService{repo: repo}
}

func (s *CollectionService) Create(ctx context.Context, userID int64, title, desc, cover string, status int32) (map[string]interface{}, error) {
	id, err := s.repo.Create(ctx, userID, title, desc, cover, status)
	if err != nil {
		return nil, err
	}
	return s.repo.GetByID(ctx, id)
}

func (s *CollectionService) GetByID(ctx context.Context, id int64) (map[string]interface{}, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *CollectionService) ListByUser(ctx context.Context, userID int64) ([]map[string]interface{}, error) {
	return s.repo.ListByUser(ctx, userID)
}

func (s *CollectionService) Update(ctx context.Context, id, userID int64, title, desc string, status int32) error {
	return s.repo.Update(ctx, id, userID, title, desc, status)
}

func (s *CollectionService) Delete(ctx context.Context, id, userID int64) error {
	return s.repo.Delete(ctx, id, userID)
}

func (s *CollectionService) AddManuscript(ctx context.Context, collectionID, manuscriptID, userID int64) error {
	return s.repo.AddManuscript(ctx, collectionID, manuscriptID, 0)
}

func (s *CollectionService) RemoveManuscript(ctx context.Context, collectionID, manuscriptID, userID int64) error {
	return s.repo.RemoveManuscript(ctx, collectionID, manuscriptID)
}

func (s *CollectionService) ListManuscripts(ctx context.Context, collectionID int64, page, limit int32) ([]int64, error) {
	return s.repo.ListManuscripts(ctx, collectionID, page, limit)
}

func (s *CollectionService) ListManuscriptsDetail(ctx context.Context, collectionID int64, page, limit int32) ([]map[string]interface{}, int64, error) {
	return s.repo.ListManuscriptsDetail(ctx, collectionID, page, limit)
}

type ShareRepository struct {
	db *sql.DB
}

func NewShareRepository(db *sql.DB) *ShareRepository {
	return &ShareRepository{db: db}
}

func (r *ShareRepository) Record(ctx context.Context, userID, manuscriptID int64, channel, ip string) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO shares (user_id, manuscript_id, channel, ip_address) VALUES ($1,$2,$3,$4)`,
		userID, manuscriptID, channel, ip)
	if err != nil {
		return err
	}
	_, err = r.db.ExecContext(ctx,
		`UPDATE manuscripts SET share_count = share_count + 1 WHERE id = $1`, manuscriptID)
	return err
}
