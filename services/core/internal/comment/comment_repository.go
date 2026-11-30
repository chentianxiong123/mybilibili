package comment

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"strings"
	"time"

	"mybilibili/core/internal/user"
	pb "mybilibili/pkg/pb"
	"mybilibili/pkg/repository"
)

type User = user.User

// comments.status 语义：0=正常（公开列表只认此值），1=待审核（违禁词/AI 驳回），
// -1=已删除。此前删除也写 1，和"待审核"混在一起；删除统一改为 -1，
// 列表继续按 status=0 过滤，待审核仍不可见但可与删除态区分。
const commentStatusPending int32 = 1

// manuscriptCountFields 是 manuscripts 上允许评论链路回退的计数列白名单，
// 防止把外部输入拼进 SQL（与 social 仓库的同名防护一致）。
var manuscriptCountFields = map[string]bool{"comment_count": true}

func checkManuscriptCountField(field string) error {
	if !manuscriptCountFields[field] {
		return fmt.Errorf("unsupported manuscript count field: %q", field)
	}
	return nil
}

// DecrementManuscriptCount 回退稿件计数；GREATEST 保证计数不被减成负数。
func (r *CommentRepository) DecrementManuscriptCount(ctx context.Context, field string, manuscriptID int64) error {
	if err := checkManuscriptCountField(field); err != nil {
		return err
	}
	return decrementManuscriptCommentCount(ctx, r.db, manuscriptID)
}

// decrementManuscriptCommentCount 供 repo 与 admin handler 共用的实际回退语句。
func decrementManuscriptCommentCount(ctx context.Context, db *sql.DB, manuscriptID int64) error {
	_, err := db.ExecContext(ctx, `UPDATE manuscripts SET comment_count = GREATEST(comment_count - 1, 0) WHERE id = $1`, manuscriptID)
	return err
}

type Comment struct {
	ID           int64
	ManuscriptID int64
	UserID       int64
	Content      string
	LikeCount    int32
	ReplyCount   int32
	Status       int32
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type Reply struct {
	ID            int64
	CommentID     int64
	UserID        int64
	ReplyToUserID sql.NullInt64
	Content       string
	LikeCount     int32
	Status        string
	CreatedAt     time.Time
	UpdatedAt     time.Time
	ManuscriptID  int64 // 由 JOIN 父评论填充（创作者列表用）
}

type CommentRepository struct {
	db *sql.DB
}

func NewCommentRepository(db *sql.DB) *CommentRepository {
	return &CommentRepository{db: db}
}

func (r *CommentRepository) CreateComment(ctx context.Context, c *Comment) (int64, error) {
	var id int64
	err := r.db.QueryRowContext(ctx,
		`INSERT INTO comments (manuscript_id, user_id, content) VALUES ($1, $2, $3) RETURNING id, created_at`,
		c.ManuscriptID, c.UserID, c.Content).Scan(&id, &c.CreatedAt)
	return id, err
}

func (r *CommentRepository) FindByID(ctx context.Context, id int64) (*Comment, error) {
	c := &Comment{}
	err := r.db.QueryRowContext(ctx,
		`SELECT id, manuscript_id, user_id, content, like_count, reply_count, status, created_at, updated_at
		 FROM comments WHERE id = $1`, id,
	).Scan(&c.ID, &c.ManuscriptID, &c.UserID, &c.Content, &c.LikeCount, &c.ReplyCount, &c.Status, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return c, nil
}

func (r *CommentRepository) ListByManuscript(ctx context.Context, manuscriptID int64, page, pageSize int32, sort string) ([]*Comment, error) {
	order := "ORDER BY created_at DESC"
	if sort == "hot" {
		order = "ORDER BY like_count DESC, created_at DESC"
	}

	if page < 1 {
		page = 1
	}
	if page > 1_000_000 {
		page = 1_000_000
	} // FINDING-012: 防 int32 溢出
	offset := (page - 1) * pageSize
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, manuscript_id, user_id, content, like_count, reply_count, status, created_at, updated_at
		 FROM comments WHERE manuscript_id = $1 AND status = 0 `+order+` LIMIT $2 OFFSET $3`,
		manuscriptID, pageSize, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []*Comment
	for rows.Next() {
		c := &Comment{}
		if err := rows.Scan(&c.ID, &c.ManuscriptID, &c.UserID, &c.Content, &c.LikeCount, &c.ReplyCount, &c.Status, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, c)
	}
	return list, nil
}

// Delete 软删除评论。仅当评论此前是 NORMAL（status=0）时更新生效，因此：
//   - 待审核（status=1）评论本就没计入 comment_count，删除不回退；
//   - 重复删除不会二次回退（幂等）。
//
// 返回所属稿件 id，供调用方回退 manuscripts.comment_count。
func (r *CommentRepository) Delete(ctx context.Context, id, userID int64) (int64, error) {
	var manuscriptID int64
	err := r.db.QueryRowContext(ctx,
		`UPDATE comments SET status = -1, updated_at = NOW()
		 WHERE id = $1 AND user_id = $2 AND status = 0
		 RETURNING manuscript_id`, id, userID).Scan(&manuscriptID)
	if err != nil {
		return 0, err
	}
	return manuscriptID, nil
}

func (r *CommentRepository) CreateReply(ctx context.Context, rep *Reply) (int64, error) {
	// status 允许调用方显式指定（命中违禁词时标 PENDING 送人工审核），
	// 不指定则沿用列表查询认的 NORMAL，避免历史数据行为变化。
	status := rep.Status
	if status == "" {
		status = replyStatusNormal
	}
	var id int64
	err := r.db.QueryRowContext(ctx,
		`INSERT INTO replies (comment_id, user_id, reply_to_user_id, content, status) VALUES ($1, $2, $3, $4, $5) RETURNING id, created_at`,
		rep.CommentID, rep.UserID, repository.NullInt64FromSQL(rep.ReplyToUserID), rep.Content, status).Scan(&id, &rep.CreatedAt)
	rep.Status = status
	return id, err
}

func (r *CommentRepository) FindReplyByID(ctx context.Context, id int64) (*Reply, error) {
	rep := &Reply{}
	err := r.db.QueryRowContext(ctx,
		`SELECT id, comment_id, user_id, reply_to_user_id, content, like_count, status, created_at, updated_at
		 FROM replies WHERE id = $1`, id,
	).Scan(&rep.ID, &rep.CommentID, &rep.UserID, &rep.ReplyToUserID, &rep.Content, &rep.LikeCount, &rep.Status, &rep.CreatedAt, &rep.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return rep, nil
}

func (r *CommentRepository) ListRepliesByComment(ctx context.Context, commentID int64, page, pageSize int32) ([]*Reply, error) {
	if page < 1 {
		page = 1
	}
	if page > 1_000_000 {
		page = 1_000_000
	} // FINDING-012: 防 int32 溢出
	offset := (page - 1) * pageSize
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, comment_id, user_id, reply_to_user_id, content, like_count, status, created_at, updated_at
		 FROM replies WHERE comment_id = $1 AND status = 'NORMAL' ORDER BY created_at ASC LIMIT $2 OFFSET $3`,
		commentID, pageSize, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []*Reply
	for rows.Next() {
		rep := &Reply{}
		if err := rows.Scan(&rep.ID, &rep.CommentID, &rep.UserID, &rep.ReplyToUserID, &rep.Content, &rep.LikeCount, &rep.Status, &rep.CreatedAt, &rep.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, rep)
	}
	return list, nil
}

// DeleteReply 软删除回复。仅 NORMAL 回复计入过稿件评论数，故只有
// status='NORMAL' 的删除才返回父评论所属稿件 id 供回退；重复删除幂等。
func (r *CommentRepository) DeleteReply(ctx context.Context, id, userID int64) (int64, error) {
	var manuscriptID int64
	err := r.db.QueryRowContext(ctx,
		`UPDATE replies r SET status = 'REMOVED', updated_at = NOW()
		 FROM comments c
		 WHERE r.id = $1 AND r.user_id = $2 AND r.status = 'NORMAL' AND c.id = r.comment_id
		 RETURNING c.manuscript_id`, id, userID).Scan(&manuscriptID)
	if err != nil {
		return 0, err
	}
	return manuscriptID, nil
}

func (r *CommentRepository) IncrementReplyCount(ctx context.Context, commentID int64) error {
	_, err := r.db.ExecContext(ctx, `UPDATE comments SET reply_count = reply_count + 1 WHERE id = $1`, commentID)
	return err
}

func (r *CommentRepository) FindUserByID(ctx context.Context, userID int64) (*User, error) {
	u := &User{}
	err := r.db.QueryRowContext(ctx,
		`SELECT id, username, nickname, avatar, level FROM users WHERE id = $1`, userID,
	).Scan(&u.ID, &u.Username, &u.Nickname, &u.Avatar, &u.Level)
	if err != nil {
		return nil, err
	}
	return u, nil
}

// FindUsersByIDs 批量查用户，返回 map[id]*User。
func (r *CommentRepository) FindUsersByIDs(ctx context.Context, ids []int64) map[int64]*User {
	out := map[int64]*User{}
	if len(ids) == 0 {
		return out
	}
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, username, nickname, avatar, level FROM users WHERE id = ANY($1)`, ids)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		u := &User{}
		if err := rows.Scan(&u.ID, &u.Username, &u.Nickname, &u.Avatar, &u.Level); err == nil {
			out[u.ID] = u
		}
	}
	return out
}

func (r *CommentRepository) IsCommentLiked(ctx context.Context, commentID, userID int64) (bool, error) {
	var count int
	err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM user_interactions WHERE target_type = 'COMMENT' AND target_id = $1 AND user_id = $2 AND interaction_type = 'LIKE'`,
		commentID, userID).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *CommentRepository) IsReplyLiked(ctx context.Context, replyID, userID int64) (bool, error) {
	var count int
	err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM user_interactions WHERE target_type = 'REPLY' AND target_id = $1 AND user_id = $2 AND interaction_type = 'LIKE'`,
		replyID, userID).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *CommentRepository) LikeTarget(ctx context.Context, targetType string, targetID, userID int64) error {
	t := strings.ToUpper(targetType)
	// 校验目标存在，避免对不存在的评论/回复点赞也返回成功
	if t == "COMMENT" {
		var exists bool
		if err := r.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM comments WHERE id = $1)`, targetID).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			return sql.ErrNoRows
		}
	} else if t == "REPLY" {
		var exists bool
		if err := r.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM replies WHERE id = $1)`, targetID).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			return sql.ErrNoRows
		}
	}
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO user_interactions (user_id, target_type, target_id, interaction_type) VALUES ($1, $2, $3, 'LIKE')
		 ON CONFLICT (user_id, target_type, target_id, interaction_type) DO NOTHING`,
		userID, t, targetID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil
	}
	if t == "COMMENT" {
		_, err = r.db.ExecContext(ctx, `UPDATE comments SET like_count = like_count + 1 WHERE id = $1`, targetID)
	} else if t == "REPLY" {
		_, err = r.db.ExecContext(ctx, `UPDATE replies SET like_count = like_count + 1 WHERE id = $1`, targetID)
	}
	return err
}

func (r *CommentRepository) UnlikeTarget(ctx context.Context, targetType string, targetID, userID int64) error {
	t := strings.ToUpper(targetType)
	res, err := r.db.ExecContext(ctx,
		`DELETE FROM user_interactions WHERE user_id = $1 AND target_type = $2 AND target_id = $3 AND interaction_type = 'LIKE'`,
		userID, t, targetID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil
	}
	if t == "COMMENT" {
		_, err = r.db.ExecContext(ctx, `UPDATE comments SET like_count = GREATEST(like_count - 1, 0) WHERE id = $1`, targetID)
	} else if t == "REPLY" {
		_, err = r.db.ExecContext(ctx, `UPDATE replies SET like_count = GREATEST(like_count - 1, 0) WHERE id = $1`, targetID)
	}
	return err
}

// BatchGetLikeCounts 批量返回评论/回复的点赞数（对齐旧版 batchGetLikeCount）。
func (r *CommentRepository) BatchGetLikeCounts(ctx context.Context, targetType string, ids []int64) (map[int64]int64, error) {
	out := make(map[int64]int64, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	table := "comments"
	if targetType == "REPLY" {
		table = "replies"
	}
	placeholders := make([]string, len(ids))
	args := make([]interface{}, len(ids))
	for i, id := range ids {
		placeholders[i] = fmt.Sprintf("$%d", i+1)
		args[i] = id
	}
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, like_count FROM `+table+` WHERE id IN (`+strings.Join(placeholders, ",")+`)`, args...)
	if err != nil {
		return out, err
	}
	defer rows.Close()
	for rows.Next() {
		var id, count int64
		rows.Scan(&id, &count)
		out[id] = count
	}
	return out, nil
}

// BatchIsLiked 批量判断用户对评论/回复的点赞态（对齐旧版 batchIsLiked）。
func (r *CommentRepository) BatchIsLiked(ctx context.Context, userID int64, targetType string, ids []int64) (map[int64]bool, error) {
	out := make(map[int64]bool, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	placeholders := make([]string, len(ids))
	args := make([]interface{}, 0, len(ids)+2)
	args = append(args, userID, targetType)
	for i, id := range ids {
		placeholders[i] = fmt.Sprintf("$%d", i+3)
		args = append(args, id)
	}
	rows, err := r.db.QueryContext(ctx,
		`SELECT target_id FROM user_interactions
		 WHERE user_id = $1 AND target_type = $2 AND interaction_type = 'like'
		  AND target_id IN (`+strings.Join(placeholders, ",")+`)`, args...)
	if err != nil {
		return out, err
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		rows.Scan(&id)
		out[id] = true
	}
	return out, nil
}

func commentToPB(c *Comment, userName, userAvatar string, userLevel int32, liked bool, replies []*pb.ReplyInfo) *pb.CommentInfo {
	return &pb.CommentInfo{
		Id:           c.ID,
		ManuscriptId: c.ManuscriptID,
		UserId:       c.UserID,
		UserName:     userName,
		UserAvatar:   userAvatar,
		UserLevel:    userLevel,
		Content:      c.Content,
		LikeCount:    c.LikeCount,
		ReplyCount:   c.ReplyCount,
		CreatedAt:    c.CreatedAt.UTC().Format(time.RFC3339),
		Liked:        liked,
		Replies:      replies,
	}
}

func replyToPB(rep *Reply, userName, userAvatar string, userLevel int32, replyToUserName string, replyToUserID int64, liked bool) *pb.ReplyInfo {
	return &pb.ReplyInfo{
		Id:              rep.ID,
		CommentId:       rep.CommentID,
		UserId:          rep.UserID,
		UserName:        userName,
		UserAvatar:      userAvatar,
		UserLevel:       userLevel,
		Content:         rep.Content,
		LikeCount:       rep.LikeCount,
		CreatedAt:       rep.CreatedAt.UTC().Format(time.RFC3339),
		ReplyToUserName: replyToUserName,
		ReplyToUserId:   replyToUserID,
		Liked:           liked,
	}
}

func (r *CommentRepository) ListCommentsByCreator(ctx context.Context, userID, manuscriptID int64, page, pageSize int32, sort, commentType string) ([]*Comment, error) {
	// commentType == "reply" 时不查 comments（由 ListRepliesByCreator 负责）
	if commentType == "reply" {
		return nil, nil
	}
	where := `JOIN manuscripts m ON m.id = comments.manuscript_id WHERE m.user_id = $1`
	args := []any{userID}
	if manuscriptID > 0 {
		where += ` AND comments.manuscript_id = $2`
		args = append(args, manuscriptID)
	}
	order := `comments.created_at DESC`
	if sort == "latest" {
		order = `comments.created_at DESC`
	} else if sort == "oldest" {
		order = `comments.created_at ASC`
	} else if sort == "likes" {
		order = `comments.like_count DESC`
	}
	offset := int64(page-1) * int64(pageSize)
	query := `SELECT comments.id, comments.manuscript_id, comments.user_id, comments.content, comments.like_count, comments.reply_count, comments.status, comments.created_at, comments.updated_at
	          FROM comments ` + where + ` ORDER BY ` + order + ` LIMIT $` + strconv.Itoa(len(args)+1) + ` OFFSET $` + strconv.Itoa(len(args)+2)
	args = append(args, pageSize, offset)
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []*Comment
	for rows.Next() {
		c := &Comment{}
		if err := rows.Scan(&c.ID, &c.ManuscriptID, &c.UserID, &c.Content, &c.LikeCount, &c.ReplyCount, &c.Status, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, c)
	}
	return list, nil
}

func (r *CommentRepository) CountCommentsByCreator(ctx context.Context, userID, manuscriptID int64, commentType string) (int64, error) {
	if commentType == "reply" {
		where := `JOIN comments c ON r.comment_id = c.id JOIN manuscripts m ON m.id = c.manuscript_id WHERE m.user_id = $1 AND r.status = 'NORMAL'`
		args := []any{userID}
		if manuscriptID > 0 {
			where += ` AND c.manuscript_id = $2`
			args = append(args, manuscriptID)
		}
		var total int64
		err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM replies r `+where, args...).Scan(&total)
		return total, err
	}
	where := `JOIN manuscripts m ON m.id = comments.manuscript_id WHERE m.user_id = $1`
	args := []any{userID}
	if manuscriptID > 0 {
		where += ` AND comments.manuscript_id = $2`
		args = append(args, manuscriptID)
	}
	var total int64
	err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM comments `+where, args...).Scan(&total)
	return total, err
}

// ListRepliesByCreator 创作者稿件下的回复列表（JOIN comments 取 manuscript_id）。
func (r *CommentRepository) ListRepliesByCreator(ctx context.Context, userID, manuscriptID int64, page, pageSize int32, sort string) ([]*Reply, error) {
	where := `JOIN comments c ON r.comment_id = c.id JOIN manuscripts m ON m.id = c.manuscript_id WHERE m.user_id = $1 AND r.status = 'NORMAL'`
	args := []any{userID}
	if manuscriptID > 0 {
		where += ` AND c.manuscript_id = $2`
		args = append(args, manuscriptID)
	}
	order := `r.created_at DESC`
	if sort == "oldest" {
		order = `r.created_at ASC`
	} else if sort == "likes" {
		order = `r.like_count DESC`
	}
	offset := int64(page-1) * int64(pageSize)
	query := `SELECT r.id, r.comment_id, r.user_id, r.reply_to_user_id, r.content, r.like_count, r.status, r.created_at, r.updated_at, c.manuscript_id
	          FROM replies r ` + where + ` ORDER BY ` + order + ` LIMIT $` + strconv.Itoa(len(args)+1) + ` OFFSET $` + strconv.Itoa(len(args)+2)
	args = append(args, pageSize, offset)
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []*Reply
	for rows.Next() {
		rep := &Reply{}
		if err := rows.Scan(&rep.ID, &rep.CommentID, &rep.UserID, &rep.ReplyToUserID, &rep.Content, &rep.LikeCount, &rep.Status, &rep.CreatedAt, &rep.UpdatedAt, &rep.ManuscriptID); err != nil {
			return nil, err
		}
		list = append(list, rep)
	}
	return list, nil
}

func (r *CommentRepository) IsCommentOwnedByCreator(ctx context.Context, commentID, userID int64) (bool, error) {
	var exists bool
	err := r.db.QueryRowContext(ctx,
		`SELECT EXISTS(SELECT 1 FROM comments c
		 JOIN manuscripts m ON m.id = c.manuscript_id
		 WHERE c.id = $1 AND m.user_id = $2)`,
		commentID, userID).Scan(&exists)
	return exists, err
}

// DeleteCommentByCreator 创作者硬删除评论。仅 NORMAL 评论计入过 comment_count，
// 所以只有 status=0 的删除才回退计数；待审核/已删除的不回退。
// 返回值保持原语义：1=删除成功，0=不存在或无权删除。
func (r *CommentRepository) DeleteCommentByCreator(ctx context.Context, commentID, userID int64) (int64, error) {
	var manuscriptID int64
	err := r.db.QueryRowContext(ctx,
		`DELETE FROM comments
		 WHERE id = $1 AND status = 0 AND manuscript_id IN (
		     SELECT id FROM manuscripts WHERE user_id = $2)
		 RETURNING manuscript_id`, commentID, userID).Scan(&manuscriptID)
	if err != nil {
		if err == sql.ErrNoRows {
			return 0, nil
		}
		return 0, err
	}
	if err := r.DecrementManuscriptCount(ctx, "comment_count", manuscriptID); err != nil {
		return 0, err
	}
	return 1, nil
}

func (r *CommentRepository) WriteContentReview(ctx context.Context, typ string, userID int64, content string) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO content_reviews (type, user_id, content) VALUES ($1, $2, $3)`, typ, userID, content)
	return err
}

func (r *CommentRepository) UpdateCommentStatus(ctx context.Context, id int64, status int) error {
	_, err := r.db.ExecContext(ctx, `UPDATE comments SET status = $1 WHERE id = $2`, status, id)
	return err
}

// DeleteReplyByCreator 创作者硬删除回复。仅 NORMAL 回复计入过 comment_count，
// 所以只有 status='NORMAL' 的删除才回退计数。
// 返回值保持原语义：1=删除成功，0=不存在或无权删除。
func (r *CommentRepository) DeleteReplyByCreator(ctx context.Context, replyID, userID int64) (int64, error) {
	var manuscriptID int64
	err := r.db.QueryRowContext(ctx,
		`WITH deleted AS (
		    DELETE FROM replies
		    WHERE id = $1 AND status = 'NORMAL' AND comment_id IN (
		        SELECT c.id FROM comments c
		        JOIN manuscripts m ON m.id = c.manuscript_id
		        WHERE m.user_id = $2)
		    RETURNING comment_id
		 )
		 SELECT c.manuscript_id FROM comments c JOIN deleted d ON d.comment_id = c.id`,
		replyID, userID).Scan(&manuscriptID)
	if err != nil {
		if err == sql.ErrNoRows {
			return 0, nil
		}
		return 0, err
	}
	if err := r.DecrementManuscriptCount(ctx, "comment_count", manuscriptID); err != nil {
		return 0, err
	}
	return 1, nil
}
