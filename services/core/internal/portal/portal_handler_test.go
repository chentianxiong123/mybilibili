package portal

import (
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
)

type permission bool

func (p permission) CheckPermission(*http.Request, string) (int64, bool) { return 1, bool(p) }

func TestValidateEditorialContent(t *testing.T) {
	id := int64(7)
	now := time.Now()
	before := now.Add(-time.Hour)
	for _, tt := range []struct {
		name  string
		e     Entry
		valid bool
	}{
		{"valid course", Entry{Kind: "course", Title: "本站课程", Published: true, ManuscriptID: &id, CoverURL: "/uploads/courses/a.webp"}, true},
		{"no official covers", Entry{Kind: "activity", Title: "活动", CoverURL: "https://i0.hdslb.com/test.jpg"}, false},
		{"no protocol relative covers", Entry{Kind: "rule", Title: "规则", CoverURL: "//evil.test/a.jpg"}, false},
		{"no path traversal", Entry{Kind: "rule", Title: "规则", CoverURL: "/uploads/../a.jpg"}, false},
		{"course needs published manuscript", Entry{Kind: "course", Title: "课程", Published: true}, false},
		{"draft course allowed", Entry{Kind: "course", Title: "课程"}, true},
		{"invalid dates", Entry{Kind: "activity", Title: "活动", StartsAt: &now, EndsAt: &before}, false},
		{"unknown kind", Entry{Kind: "music", Title: "标题"}, false},
		{"empty title", Entry{Kind: "activity", Title: "  "}, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			err := validate(&tt.e)
			if tt.valid {
				require.NoError(t, err)
			} else {
				require.Error(t, err)
			}
		})
	}
}

func TestAdminWriteRequiresPermissionBeforeDatabaseAccess(t *testing.T) {
	h := NewHandler(nil, permission(false))
	w := httptest.NewRecorder()
	h.admin(w, httptest.NewRequest("POST", "/api/v1/admin/portal/entries", strings.NewReader(`{"kind":"activity","title":"活动"}`)))
	require.Equal(t, 403, w.Code)
}

func TestAdminRejectsMalformedOrConflictingWrites(t *testing.T) {
	h := NewHandler(nil, permission(true))
	for _, body := range []string{`{"id":3,"kind":"activity","title":"活动"}`, `{"kind":"activity","title":"活动","linkUrl":"https://www.bilibili.com"}`, `{"kind":"activity","title":"活动"}{}`, `{"kind":"course","title":"课程","published":true}`} {
		w := httptest.NewRecorder()
		h.admin(w, httptest.NewRequest("POST", "/api/v1/admin/portal/entries", strings.NewReader(body)))
		require.Equal(t, 400, w.Code, body)
	}
}

func TestPrivateActivityListRequiresLogin(t *testing.T) {
	h := NewHandler(nil, nil)
	w := httptest.NewRecorder()
	h.list(w, httptest.NewRequest("GET", "/api/v1/portal/entries?kind=activity&mine=true", nil))
	require.Equal(t, 401, w.Code)
}

func TestActivityParticipationRequiresLogin(t *testing.T) {
	h := NewHandler(nil, nil)
	w := httptest.NewRecorder()
	h.participate(w, httptest.NewRequest("POST", "/api/v1/portal/activities/1/participation", nil))
	require.Equal(t, 401, w.Code)
}

func TestPublicListHidesDraftsAndOtherUsersParticipation(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()
	mock.ExpectQuery(`SELECT COUNT[(][*][)].*portal_entries`).WithArgs("activity", false, true, int64(177)).WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectQuery(`SELECT e.id.*portal_entries`).WithArgs("activity", false, true, int64(177), 20, 0).WillReturnRows(sqlmock.NewRows([]string{"id"}))
	list, total, err := NewRepository(db).List(context.Background(), "activity", false, true, 177, 1, 20)
	require.NoError(t, err)
	require.NotNil(t, list)
	require.Empty(t, list)
	require.Zero(t, total)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestParticipationHonorsPublicationAndDates(t *testing.T) {
	now := time.Now()
	before := now.Add(-time.Hour)
	after := now.Add(time.Hour)
	for _, tt := range []struct {
		name       string
		published  bool
		start, end *time.Time
		allowed    bool
	}{
		{"active", true, &before, &after, true}, {"not started", true, &after, nil, false}, {"ended", true, nil, &before, false}, {"unpublished", false, nil, nil, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			require.NoError(t, err)
			defer db.Close()
			mock.ExpectBegin()
			mock.ExpectQuery(`SELECT published,starts_at,ends_at.*FOR UPDATE`).WithArgs(int64(8)).WillReturnRows(sqlmock.NewRows([]string{"published", "starts_at", "ends_at"}).AddRow(tt.published, tt.start, tt.end))
			if tt.allowed {
				mock.ExpectExec(`INSERT INTO portal_activity_participants.*ON CONFLICT DO NOTHING`).WithArgs(int64(8), int64(177)).WillReturnResult(sqlmock.NewResult(0, 1))
				mock.ExpectCommit()
			} else {
				mock.ExpectRollback()
			}
			err = NewRepository(db).Participate(context.Background(), 8, 177, true)
			if tt.allowed {
				require.NoError(t, err)
			} else {
				require.ErrorIs(t, err, ErrActivityClosed)
			}
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestCancelParticipationUsesAuthenticatedUserAndWorksAfterClosure(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()
	mock.ExpectBegin()
	mock.ExpectQuery(`SELECT published,starts_at,ends_at.*FOR UPDATE`).WithArgs(int64(8)).WillReturnRows(sqlmock.NewRows([]string{"published", "starts_at", "ends_at"}).AddRow(false, nil, nil))
	mock.ExpectExec(`DELETE FROM portal_activity_participants WHERE entry_id=[$]1 AND user_id=[$]2`).WithArgs(int64(8), int64(177)).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	require.NoError(t, NewRepository(db).Participate(context.Background(), 8, 177, false))
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestCourseCannotPublishUnpublishedVideo(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()
	id := int64(42)
	mock.ExpectQuery(`SELECT EXISTS.*manuscripts.*status=3`).WithArgs(id).WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(false))
	err = NewRepository(db).Save(context.Background(), &Entry{Kind: "course", Title: "测试", ManuscriptID: &id, Published: true})
	require.ErrorIs(t, err, ErrUnpublishedVideo)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUpdateMissingEntryReturnsNotFound(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()
	mock.ExpectExec(`UPDATE portal_entries`).WillReturnResult(sqlmock.NewResult(0, 0))
	require.ErrorIs(t, NewRepository(db).Save(context.Background(), &Entry{ID: 123, Kind: "activity", Title: "不存在"}), sql.ErrNoRows)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestMusicQueryIncludesChildrenAndStableHotOrdering(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()
	mock.ExpectQuery(`WITH RECURSIVE channel.*SELECT COUNT`).WithArgs(int64(3), int64(0), "").WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectQuery(`WITH RECURSIVE channel.*ORDER BY m.view_count DESC,m.like_count DESC,m.id DESC`).WithArgs(int64(3), int64(0), "", 12, 12).WillReturnRows(sqlmock.NewRows([]string{"id"}))
	list, total, err := NewRepository(db).Videos(context.Background(), "music", "hot", "", 0, 2, 12)
	require.NoError(t, err)
	require.Empty(t, list)
	require.Zero(t, total)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestVideosRejectUnknownFilters(t *testing.T) {
	h := NewHandler(nil, nil)
	for _, query := range []string{"section=official&sort=hot", "section=music&sort=weekly", "section=music&sort=hot&page=100001"} {
		w := httptest.NewRecorder()
		h.videos(w, httptest.NewRequest("GET", "/api/v1/portal/videos?"+query, nil))
		require.Equal(t, 400, w.Code)
	}
}
