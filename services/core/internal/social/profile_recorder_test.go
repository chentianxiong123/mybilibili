package social

import (
	"context"
	"net/http"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"mybilibili/pkg/pb"
)

func TestTitleKeywords(t *testing.T) {
	got := titleKeywords("Go语言 人工智能 入门教程 the best")
	assert.Contains(t, got, "go")
	assert.Contains(t, got, "入门") // 中文 2-gram
	assert.Contains(t, got, "教程")
	assert.NotContains(t, got, "the")
	assert.LessOrEqual(t, len(got), 8)
}

func TestLikeManuscript_RecorderGetsTags(t *testing.T) {
	svc, mock := newInteractionSvc(t)
	ctx := context.Background()
	rec := &fakeProfileRecorder{}
	svc.SetProfileRecorder(rec)

	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM user_interactions`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectExec(`INSERT INTO user_interactions`).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`UPDATE manuscripts SET like_count`).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`INSERT INTO manuscript_daily_metrics`).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery(`SELECT COALESCE\(m.category_id, 0\)`).WithArgs(int64(9)).
		WillReturnRows(profileHintRows(7, "科技", "Go语言入门", "golang,编程"))
	mock.ExpectQuery(`SELECT like_count FROM manuscripts`).
		WillReturnRows(sqlmock.NewRows([]string{"like_count"}).AddRow(1))

	_, err := svc.LikeManuscript(ctx, &pb.LikeManuscriptRequest{UserId: 1, ManuscriptId: 9})
	require.NoError(t, err)
	assert.Equal(t, 1, rec.likes)
	assert.Equal(t, int64(7), rec.lastCat)
	assert.Contains(t, rec.lastTags, "科技")
	assert.Contains(t, rec.lastTags, "golang")
	assert.Contains(t, rec.lastTags, "go")
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestCollectManuscript_RecorderGetsTags(t *testing.T) {
	svc, mock := newInteractionSvc(t)
	ctx := context.Background()
	rec := &fakeProfileRecorder{}
	svc.SetProfileRecorder(rec)

	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM user_interactions`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectExec(`INSERT INTO user_interactions`).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`UPDATE manuscripts SET collect_count`).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`INSERT INTO manuscript_daily_metrics`).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery(`SELECT COALESCE\(m.category_id, 0\)`).WithArgs(int64(12)).
		WillReturnRows(profileHintRows(3, "数学", "线性代数", ""))

	_, err := svc.CollectManuscript(ctx, &pb.CollectManuscriptRequest{UserId: 2, ManuscriptId: 12})
	require.NoError(t, err)
	assert.Equal(t, 1, rec.collects)
	assert.Equal(t, int64(3), rec.lastCat)
	assert.Contains(t, rec.lastTags, "数学")
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestAddWatchHistory_RecordsProfileWatch(t *testing.T) {
	svc, mock := newInteractionSvc(t)
	ctx := context.Background()
	rec := &fakeProfileRecorder{}
	svc.SetProfileRecorder(rec)

	mock.ExpectExec(`INSERT INTO watch_history`).WithArgs(int64(1), int64(9), int32(30)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery(`SELECT COALESCE\(m.category_id, 0\)`).WithArgs(int64(9)).
		WillReturnRows(profileHintRows(5, "运动", "跑步训练", ""))

	_, err := svc.AddWatchHistory(ctx, &pb.AddWatchHistoryRequest{UserId: 1, ManuscriptId: 9, ProgressSeconds: 30})
	require.NoError(t, err)
	assert.Equal(t, 1, rec.watches)
	assert.Equal(t, int64(5), rec.lastCat)
	assert.Equal(t, int64(30), rec.lastSecs)
	assert.Contains(t, rec.lastTags, "运动")
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestAddWatchHistory_RecorderDBErrorDegrades(t *testing.T) {
	svc, mock := newInteractionSvc(t)
	rec := &fakeProfileRecorder{}
	svc.SetProfileRecorder(rec)

	mock.ExpectExec(`INSERT INTO watch_history`).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery(`SELECT COALESCE\(m.category_id, 0\)`).WillReturnError(assert.AnError)

	_, err := svc.AddWatchHistory(context.Background(), &pb.AddWatchHistoryRequest{UserId: 1, ManuscriptId: 9})
	require.NoError(t, err) // 画像失败不能影响观看历史写入
	assert.Equal(t, 1, rec.watches)
	assert.Equal(t, int64(0), rec.lastCat)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestHandleWatchHistory_Post_RecordsProfile(t *testing.T) {
	h, mock := newMockSocialHandler(t)
	rec := &fakeProfileRecorder{}
	setWatchRecorder(rec)
	t.Cleanup(func() { setWatchRecorder(nil) })

	mock.ExpectExec(`INSERT INTO watch_history`).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery(`SELECT COALESCE\(m.category_id, 0\)`).WithArgs(int64(9)).
		WillReturnRows(profileHintRows(11, "科技", "Go教程", "go"))

	w := doReq(muxForSocial(h), "POST", "/api/v1/watch-history?manuscript_id=9&progress_seconds=45", "", map[string]string{"X-User-Id": "1"})
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, 1, rec.watches)
	assert.Equal(t, int64(11), rec.lastCat)
	assert.Equal(t, int64(45), rec.lastSecs)
	assert.Contains(t, rec.lastTags, "科技")
	require.NoError(t, mock.ExpectationsWereMet())
}
