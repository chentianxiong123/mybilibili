package tracking

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
)

func TestStoreInsertBatch(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()
	store := NewStore(db)

	events := []Event{
		{Event: EventPageView, Page: "/", Target: "", Props: json.RawMessage(`{}`), UserID: 7, SessionID: "s1", IP: "1.2.3.4", UserAgent: "ua"},
		{Event: EventClick, Page: "/video/1", Target: "like", Props: json.RawMessage(`{"id":1}`), UserID: 0, SessionID: "s1", IP: "1.2.3.4", UserAgent: "ua"},
	}
	// 两条事件 = 18 个占位符，一条 SQL 多 VALUES；共用一个 prepared statement。
	mock.ExpectPrepare(`INSERT INTO user_events \(event, page, target, props, user_id, session_id, ip, user_agent, occurred_at\) VALUES \(\$1, \$2, \$3, \$4, \$5, \$6, \$7, \$8, \$9\), \(\$10, \$11, \$12, \$13, \$14, \$15, \$16, \$17, \$18\)`).
		ExpectExec().
		WithArgs("page_view", "/", "", `{}`, int64(7), "s1", "1.2.3.4", "ua", sqlmock.AnyArg(),
			"click", "/video/1", "like", `{"id":1}`, int64(0), "s1", "1.2.3.4", "ua", sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(1, 2))
	require.NoError(t, store.Insert(context.Background(), events))
	require.NoError(t, mock.ExpectationsWereMet())

	// 下一批独立 Prepare（占位符数量相同），不会复用已关闭的 statement。
	mock.ExpectPrepare(`INSERT INTO user_events`).ExpectExec().
		WillReturnResult(sqlmock.NewResult(2, 2))
	require.NoError(t, store.Insert(context.Background(), events))
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestStoreInsertEmptyAndOversize(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()
	store := NewStore(db)

	require.NoError(t, store.Insert(context.Background(), nil))
	require.Error(t, store.Insert(context.Background(), make([]Event, MaxBatchSize+1)))
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestStoreInsertPrepareError(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()
	store := NewStore(db)

	mock.ExpectPrepare(`INSERT INTO user_events`).WillReturnError(context.DeadlineExceeded)
	require.Error(t, store.Insert(context.Background(), []Event{{Event: EventClick, Page: "/"}}))
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestStoreStats(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()
	store := NewStore(db)

	rows := sqlmock.NewRows([]string{"event", "page", "count"}).
		AddRow("page_view", "/", int64(120)).
		AddRow("click", "like", int64(8))
	mock.ExpectQuery(`SELECT event, page, COUNT\(\*\) FROM user_events`).
		WithArgs(7).
		WillReturnRows(rows)
	got, err := store.Stats(context.Background(), 7)
	require.NoError(t, err)
	require.Equal(t, []StatsRow{
		{Event: "page_view", Page: "/", Count: 120},
		{Event: "click", Page: "like", Count: 8},
	}, got)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestStoreStatsError(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()
	store := NewStore(db)

	mock.ExpectQuery(`SELECT event, page`).WillReturnError(context.DeadlineExceeded)
	_, err = store.Stats(context.Background(), 7)
	require.Error(t, err)
	require.NoError(t, mock.ExpectationsWereMet())
}
