package social

import (
	"context"
	"database/sql"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"mybilibili/pkg/pb"
)

func newInteractionSvc(t *testing.T) (*InteractionService, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	require.NoError(t, err)
	t.Cleanup(func() { db.Close() })
	svc := NewInteractionService(NewInteractionRepository(db))
	svc.SetDB(db)
	// SetProfileRecorder 会同时注册 HTTP 观看路径共享的 recorder，测试结束清理。
	t.Cleanup(func() { setWatchRecorder(nil) })
	return svc, mock
}

func TestInteractionService_LikeManuscript_FirstTime(t *testing.T) {
	svc, mock := newInteractionSvc(t)
	ctx := context.Background()

	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM user_interactions`).
		WithArgs(int64(1), "MANUSCRIPT", int64(9), "LIKE").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectExec(`INSERT INTO user_interactions`).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`UPDATE manuscripts SET like_count`).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`INSERT INTO manuscript_daily_metrics`).WillReturnResult(sqlmock.NewResult(0, 1))
	// 响应回 manuscripts.like_count（页面展示口径），不是 user_interactions 行数
	mock.ExpectQuery(`SELECT like_count FROM manuscripts`).
		WithArgs(int64(9)).
		WillReturnRows(sqlmock.NewRows([]string{"like_count"}).AddRow(8))

	resp, err := svc.LikeManuscript(ctx, &pb.LikeManuscriptRequest{UserId: 1, ManuscriptId: 9})
	require.NoError(t, err)
	assert.True(t, resp.Liked)
	assert.Equal(t, int32(8), resp.LikeCount)
	require.NoError(t, mock.ExpectationsWereMet())
}

type fakeProfileRecorder struct {
	likes    int
	collects int
	watches  int
	lastCat  int64
	lastTags []string
	lastSecs int64
}

func (f *fakeProfileRecorder) RecordWatch(ctx context.Context, userID, categoryID int64, tags []string, duration int64) error {
	f.watches++
	f.lastCat = categoryID
	f.lastTags = tags
	f.lastSecs = duration
	return nil
}
func (f *fakeProfileRecorder) RecordLike(ctx context.Context, userID, categoryID int64, tags []string) error {
	f.likes++
	f.lastCat = categoryID
	f.lastTags = tags
	return nil
}
func (f *fakeProfileRecorder) RecordCollect(ctx context.Context, userID, categoryID int64, tags []string) error {
	f.collects++
	f.lastCat = categoryID
	f.lastTags = tags
	return nil
}

// profileHintRows 是 manuscriptProfileHints 的 SQL 返回行：category_id / 分类名 / 标题 / 已有标签CSV。
func profileHintRows(catID int64, category, title, tags string) *sqlmock.Rows {
	return sqlmock.NewRows([]string{"category_id", "category_name", "title", "tag_csv"}).
		AddRow(catID, category, title, tags)
}

type fakeNotifier struct {
	msgs []string
}

func (f *fakeNotifier) SendMessage(ctx context.Context, senderID, receiverID int64, content string, msgType int32) {
	f.msgs = append(f.msgs, content)
}

func (f *fakeNotifier) SendNotification(ctx context.Context, senderID, receiverID int64, content string, msgType int32, targetID, commentID int64) {
	f.msgs = append(f.msgs, content)
}

func TestInteractionService_LikeManuscript_WithRecorderAndNotifier(t *testing.T) {
	svc, mock := newInteractionSvc(t)
	ctx := context.Background()

	rec := &fakeProfileRecorder{}
	not := &fakeNotifier{}
	svc.SetProfileRecorder(rec)
	svc.SetNotifier(not)

	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM user_interactions`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectExec(`INSERT INTO user_interactions`).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`UPDATE manuscripts SET like_count`).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`INSERT INTO manuscript_daily_metrics`).WillReturnResult(sqlmock.NewResult(0, 1))
	// sendLikeNotification 路径：查稿件作者（先于 profileRecorder）
	mock.ExpectQuery(`SELECT user_id.*FROM manuscripts`).WithArgs(int64(9)).WillReturnRows(sqlmock.NewRows([]string{"user_id", "title"}).AddRow(100, "测试视频"))
	// profileRecorder 路径：后查分类 / 分类名 / 标题 / 已有标签
	mock.ExpectQuery(`SELECT COALESCE\(m.category_id, 0\)`).
		WithArgs(int64(9)).WillReturnRows(profileHintRows(2, "科技", "Go语言入门", "go,编程"))
	mock.ExpectQuery(`SELECT like_count FROM manuscripts`).
		WithArgs(int64(9)).
		WillReturnRows(sqlmock.NewRows([]string{"like_count"}).AddRow(8))

	resp, err := svc.LikeManuscript(ctx, &pb.LikeManuscriptRequest{UserId: 1, ManuscriptId: 9})
	require.NoError(t, err)
	assert.True(t, resp.Liked)
	assert.Equal(t, int32(8), resp.LikeCount)
	assert.Equal(t, 1, rec.likes)
	assert.Equal(t, int64(2), rec.lastCat)
	require.Len(t, not.msgs, 1)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestInteractionService_LikeManuscript_NoOwnerSkipsNotify(t *testing.T) {
	svc, mock := newInteractionSvc(t)
	ctx := context.Background()

	not := &fakeNotifier{}
	svc.SetNotifier(not)

	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM user_interactions`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectExec(`INSERT INTO user_interactions`).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`UPDATE manuscripts SET like_count`).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`INSERT INTO manuscript_daily_metrics`).WillReturnResult(sqlmock.NewResult(0, 1))
	// 作者不存在 → 不通知
	mock.ExpectQuery(`SELECT user_id.*FROM manuscripts`).WithArgs(int64(9)).WillReturnRows(sqlmock.NewRows([]string{"user_id", "title"}).AddRow(0, ""))
	mock.ExpectQuery(`SELECT like_count FROM manuscripts`).
		WithArgs(int64(9)).
		WillReturnRows(sqlmock.NewRows([]string{"like_count"}).AddRow(3))

	_, err := svc.LikeManuscript(ctx, &pb.LikeManuscriptRequest{UserId: 1, ManuscriptId: 9})
	require.NoError(t, err)
	assert.Empty(t, not.msgs)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestInteractionService_LikeManuscript_AlreadyLiked(t *testing.T) {
	svc, mock := newInteractionSvc(t)
	ctx := context.Background()

	// 已点赞 → 不再 INSERT / UPDATE，但仍回 like_count
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM user_interactions`).
		WithArgs(int64(1), "MANUSCRIPT", int64(9), "LIKE").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	mock.ExpectQuery(`SELECT like_count FROM manuscripts`).
		WithArgs(int64(9)).
		WillReturnRows(sqlmock.NewRows([]string{"like_count"}).AddRow(11))

	resp, err := svc.LikeManuscript(ctx, &pb.LikeManuscriptRequest{UserId: 1, ManuscriptId: 9})
	require.NoError(t, err)
	assert.True(t, resp.Liked)
	assert.Equal(t, int32(11), resp.LikeCount)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestInteractionService_UnlikeManuscript(t *testing.T) {
	svc, mock := newInteractionSvc(t)
	ctx := context.Background()

	// HasInteraction → 1，才走删除 + 计数 -1
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM user_interactions`).
		WithArgs(int64(1), "MANUSCRIPT", int64(9), "LIKE").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	mock.ExpectExec(`DELETE FROM user_interactions`).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`UPDATE manuscripts SET like_count = GREATEST`).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`INSERT INTO manuscript_daily_metrics`).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery(`SELECT like_count FROM manuscripts`).
		WithArgs(int64(9)).
		WillReturnRows(sqlmock.NewRows([]string{"like_count"}).AddRow(7))

	resp, err := svc.UnlikeManuscript(ctx, &pb.UnlikeManuscriptRequest{UserId: 1, ManuscriptId: 9})
	require.NoError(t, err)
	assert.False(t, resp.Liked)
	assert.Equal(t, int32(7), resp.LikeCount)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestInteractionService_UnlikeManuscript_NotLiked_IsIdempotent(t *testing.T) {
	svc, mock := newInteractionSvc(t)
	ctx := context.Background()

	// 没点过赞的用户取消点赞：什么都不该动，计数不变
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM user_interactions`).
		WithArgs(int64(1), "MANUSCRIPT", int64(9), "LIKE").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectQuery(`SELECT like_count FROM manuscripts`).
		WithArgs(int64(9)).
		WillReturnRows(sqlmock.NewRows([]string{"like_count"}).AddRow(7))

	resp, err := svc.UnlikeManuscript(ctx, &pb.UnlikeManuscriptRequest{UserId: 1, ManuscriptId: 9})
	require.NoError(t, err)
	assert.False(t, resp.Liked)
	assert.Equal(t, int32(7), resp.LikeCount)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestInteractionService_CoinManuscript_Success(t *testing.T) {
	svc, mock := newInteractionSvc(t)
	ctx := context.Background()

	// 原子投币：事务内先条件扣减 + RETURNING，再写互动与计数。
	mock.ExpectBegin()
	mock.ExpectQuery(`UPDATE users SET coin_count = coin_count - \$1 WHERE id = \$2 AND coin_count >= \$1 RETURNING coin_count`).
		WithArgs(int64(1), int64(1)).
		WillReturnRows(sqlmock.NewRows([]string{"coin_count"}).AddRow(4))
	mock.ExpectExec(`INSERT INTO user_interactions`).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`UPDATE manuscripts SET coin_count`).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	mock.ExpectExec(`INSERT INTO manuscript_daily_metrics`).WillReturnResult(sqlmock.NewResult(0, 1))

	resp, err := svc.CoinManuscript(ctx, &pb.CoinManuscriptRequest{UserId: 1, ManuscriptId: 9})
	require.NoError(t, err)
	assert.True(t, resp.Success)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestInteractionService_CoinManuscript_Insufficient(t *testing.T) {
	svc, mock := newInteractionSvc(t)
	// 原子条件扣减：余额不足 → UPDATE ... RETURNING 无行。
	mock.ExpectBegin()
	mock.ExpectQuery(`UPDATE users SET coin_count = coin_count - \$1 WHERE id = \$2 AND coin_count >= \$1 RETURNING coin_count`).
		WillReturnError(sql.ErrNoRows)
	mock.ExpectRollback()

	_, err := svc.CoinManuscript(context.Background(), &pb.CoinManuscriptRequest{UserId: 1, ManuscriptId: 9})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "insufficient coins")
}

func TestInteractionService_CollectManuscript(t *testing.T) {
	svc, mock := newInteractionSvc(t)
	ctx := context.Background()

	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM user_interactions`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectExec(`INSERT INTO user_interactions`).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`UPDATE manuscripts SET collect_count`).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`INSERT INTO manuscript_daily_metrics`).WillReturnResult(sqlmock.NewResult(0, 1))

	resp, err := svc.CollectManuscript(ctx, &pb.CollectManuscriptRequest{UserId: 1, ManuscriptId: 9})
	require.NoError(t, err)
	assert.True(t, resp.Collected)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestInteractionService_UncollectManuscript(t *testing.T) {
	svc, mock := newInteractionSvc(t)
	mock.ExpectExec(`DELETE FROM user_interactions`).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`UPDATE manuscripts SET collect_count = GREATEST`).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`INSERT INTO manuscript_daily_metrics`).WillReturnResult(sqlmock.NewResult(0, 1))

	resp, err := svc.UncollectManuscript(context.Background(), &pb.UncollectManuscriptRequest{UserId: 1, ManuscriptId: 9})
	require.NoError(t, err)
	assert.False(t, resp.Collected)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestInteractionService_ShareManuscript(t *testing.T) {
	svc, mock := newInteractionSvc(t)
	mock.ExpectExec(`INSERT INTO user_interactions`).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`UPDATE manuscripts SET share_count`).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`INSERT INTO manuscript_daily_metrics`).WillReturnResult(sqlmock.NewResult(0, 1))

	resp, err := svc.ShareManuscript(context.Background(), &pb.ShareManuscriptRequest{UserId: 1, ManuscriptId: 9})
	require.NoError(t, err)
	assert.True(t, resp.Success)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestInteractionService_GetInteractionStatus(t *testing.T) {
	svc, mock := newInteractionSvc(t)
	for i := 0; i < 3; i++ {
		mock.ExpectQuery(`SELECT COUNT\(\*\) FROM user_interactions`).WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	}
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM user_interactions WHERE target_type`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(2))

	resp, err := svc.GetInteractionStatus(context.Background(), &pb.GetInteractionStatusRequest{UserId: 1, ManuscriptId: 9})
	require.NoError(t, err)
	assert.False(t, resp.Liked)
	assert.False(t, resp.Collected)
	assert.False(t, resp.Shared)
	assert.Equal(t, int32(2), resp.CoinCount)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestInteractionService_FollowUser_WithoutFollowService(t *testing.T) {
	svc, mock := newInteractionSvc(t)
	resp, err := svc.FollowUser(context.Background(), &pb.FollowUserRequest{UserId: 1, TargetUserId: 2})
	// 没有 followSvc 时不能伪造成功：应当返回错误，且没有任何 DB 副作用。
	require.Error(t, err)
	assert.Nil(t, resp)
	assert.Equal(t, codes.Internal, status.Code(err))
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestInteractionService_GetFollowCount_WithoutFollowService(t *testing.T) {
	svc, mock := newInteractionSvc(t)
	resp, err := svc.GetFollowCount(context.Background(), &pb.GetFollowCountRequest{UserId: 1})
	require.NoError(t, err)
	assert.Equal(t, int32(0), resp.FollowingCount)
	assert.Equal(t, int32(0), resp.FollowerCount)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestInteractionService_GetLikedManuscripts(t *testing.T) {
	svc, mock := newInteractionSvc(t)
	mock.ExpectQuery(`SELECT target_id FROM user_interactions`).
		WithArgs(int64(1), "MANUSCRIPT", "LIKE").
		WillReturnRows(sqlmock.NewRows([]string{"target_id"}).AddRow(5).AddRow(6))

	resp, err := svc.GetLikedManuscripts(context.Background(), &pb.GetLikedManuscriptsRequest{UserId: 1})
	require.NoError(t, err)
	assert.Equal(t, []int64{5, 6}, resp.ManuscriptIds)
}

func TestInteractionService_GetCollectedManuscripts(t *testing.T) {
	svc, mock := newInteractionSvc(t)
	mock.ExpectQuery(`SELECT target_id FROM user_interactions`).
		WithArgs(int64(1), "MANUSCRIPT", "COLLECT").
		WillReturnRows(sqlmock.NewRows([]string{"target_id"}).AddRow(8))

	resp, err := svc.GetCollectedManuscripts(context.Background(), &pb.GetCollectedManuscriptsRequest{UserId: 1})
	require.NoError(t, err)
	assert.Equal(t, []int64{8}, resp.ManuscriptIds)
}

func TestInteractionService_WatchHistory(t *testing.T) {
	svc, mock := newInteractionSvc(t)
	ctx := context.Background()

	mock.ExpectExec(`INSERT INTO watch_history`).WithArgs(int64(1), int64(9), int32(30)).WillReturnResult(sqlmock.NewResult(0, 1))
	_, err := svc.AddWatchHistory(ctx, &pb.AddWatchHistoryRequest{UserId: 1, ManuscriptId: 9, ProgressSeconds: 30})
	require.NoError(t, err)

	mock.ExpectQuery(`SELECT m.id, m.title`).WillReturnRows(sqlmock.NewRows([]string{"id", "title", "cover_url", "progress_seconds", "duration_seconds", "watched_at"}))
	resp, err := svc.GetWatchHistory(ctx, &pb.GetWatchHistoryRequest{UserId: 1, Page: 1, PageSize: 20})
	require.NoError(t, err)
	assert.Empty(t, resp.Items)

	mock.ExpectExec(`DELETE FROM watch_history`).WithArgs(int64(1)).WillReturnResult(sqlmock.NewResult(0, 1))
	_, err = svc.ClearWatchHistory(ctx, &pb.ClearWatchHistoryRequest{UserId: 1})
	require.NoError(t, err)
	require.NoError(t, mock.ExpectationsWereMet())
}

// TestInteractionService_CoinManuscript_MultipleCoins 回归：请求投 2 币必须真实扣 2 币，
// 计数也加 2（此前只校验 2 币余额，实际恒扣 1 币）。
func TestInteractionService_CoinManuscript_MultipleCoins(t *testing.T) {
	svc, mock := newInteractionSvc(t)
	mock.ExpectBegin()
	// 关键断言：扣减参数必须是请求的 2 币
	mock.ExpectQuery(`UPDATE users SET coin_count`).
		WithArgs(int64(2), int64(1)).
		WillReturnRows(sqlmock.NewRows([]string{"coin_count"}).AddRow(3))
	mock.ExpectExec(`INSERT INTO user_interactions`).
		WithArgs(int64(1), int64(9), int64(2)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	// 稿件计数也必须 +2
	mock.ExpectExec(`UPDATE manuscripts SET coin_count`).
		WithArgs(int64(2), int64(9)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	mock.ExpectExec(`INSERT INTO manuscript_daily_metrics`).
		WillReturnResult(sqlmock.NewResult(0, 1))

	resp, err := svc.CoinManuscript(context.Background(),
		&pb.CoinManuscriptRequest{UserId: 1, ManuscriptId: 9, CoinCount: 2})
	require.NoError(t, err)
	assert.True(t, resp.Success)
	require.NoError(t, mock.ExpectationsWereMet())
}
