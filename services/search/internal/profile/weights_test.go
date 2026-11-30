package profile

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRecord_IncrementsWeights(t *testing.T) {
	svc, _ := newTestServiceWithFake(t)
	ctx := context.Background()

	require.NoError(t, svc.RecordWatch(ctx, 7, 5, []string{"游戏", "电竞"}, 120))
	require.NoError(t, svc.RecordLike(ctx, 7, 5, []string{"电竞", "电竞", "游戏"}))
	require.NoError(t, svc.RecordCollect(ctx, 7, 9, nil))

	p, err := svc.Get(ctx, 7)
	require.NoError(t, err)
	assert.Equal(t, map[string]int{"5": 2, "9": 1}, p.CategoryWeights)
	assert.Equal(t, map[string]int{"游戏": 2, "电竞": 2}, p.TagWeights) // 同一次行为内重复标签只计一次
	assert.Equal(t, []int64{5, 9}, p.FavoriteCategories)
	assert.Equal(t, []string{"游戏", "电竞"}, p.Tags)
	assert.Equal(t, int64(1), p.WatchCount)
	assert.Equal(t, int64(1), p.LikeCount)
	assert.Equal(t, int64(1), p.CollectCount)
}

func TestRecord_DecaysStaleWeights(t *testing.T) {
	svc, store := newTestServiceWithFake(t)
	stale := time.Now().Add(-time.Duration(decayDays()+10) * 24 * time.Hour)
	store.profiles[8] = &Profile{
		ID: "old", UserID: 8, UpdatedAt: stale,
		FavoriteCategories: []int64{5}, Tags: []string{"game"},
		CategoryWeights: map[string]int{"5": 9}, TagWeights: map[string]int{"game": 7},
	}

	require.NoError(t, svc.RecordWatch(context.Background(), 8, 5, []string{"game"}, 30))
	p, err := svc.Get(context.Background(), 8)
	require.NoError(t, err)
	// 旧权重减半后再 +1 本次行为；最近更新过的画像不受衰减影响。
	assert.Equal(t, 5, p.CategoryWeights["5"]) // 9/2=4, +1
	assert.Equal(t, 4, p.TagWeights["game"])   // 7/2=3, +1
	assert.WithinDuration(t, time.Now(), p.UpdatedAt, time.Minute)
}

func TestApplyDecay_KeepsMinimumOneAndIsIdempotent(t *testing.T) {
	p := &Profile{
		UpdatedAt:       time.Now().Add(-90 * 24 * time.Hour),
		CategoryWeights: map[string]int{"1": 1, "2": 8},
		TagWeights:      map[string]int{"a": 3},
	}
	applyDecay(p, time.Now())
	assert.Equal(t, 1, p.CategoryWeights["1"])
	assert.Equal(t, 4, p.CategoryWeights["2"])
	assert.Equal(t, 1, p.TagWeights["a"])
	applyDecay(p, time.Now())
	assert.Equal(t, 2, p.CategoryWeights["2"])
}

func TestProfile_JSONFieldNames(t *testing.T) {
	p := &Profile{UserID: 3, Tags: []string{"tech"}, FavoriteCategories: []int64{11},
		CategoryWeights: map[string]int{"11": 2}, TagWeights: map[string]int{"tech": 2},
		WatchCount: 4, LikeCount: 5, CollectCount: 6}
	b, err := json.Marshal(p)
	require.NoError(t, err)
	var m map[string]any
	require.NoError(t, json.Unmarshal(b, &m))
	for _, key := range []string{"tags", "favorite_categories", "category_weights", "tag_weights",
		"watch_count", "like_count", "collect_count"} {
		assert.Contains(t, m, key)
	}
}

func TestReadPreferences_FromJSONB(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	doc := fmt.Sprintf(`{"id":"p1","user_id":42,"tags":["游戏"],"favorite_categories":[7],
		"category_weights":{"7":3},"tag_weights":{"游戏":3},"watch_count":3,
		"like_count":1,"collect_count":0,"updated_at":%q}`, time.Now().UTC().Format(time.RFC3339))
	mock.ExpectQuery(`SELECT doc_json FROM jsonb_documents`).
		WithArgs("42").
		WillReturnRows(sqlmock.NewRows([]string{"doc_json"}).AddRow(doc))

	prefs, err := ReadPreferences(context.Background(), db, 42)
	require.NoError(t, err)
	require.NotNil(t, prefs)
	assert.Equal(t, int64(42), prefs.UserID)
	assert.Equal(t, []int64{7}, prefs.FavoriteCategories)
	assert.Equal(t, map[string]int{"7": 3}, prefs.CategoryWeights)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestReadPreferences_MissingAndNoDB(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()
	mock.ExpectQuery(`SELECT doc_json FROM jsonb_documents`).
		WillReturnError(sql.ErrNoRows)

	prefs, err := ReadPreferences(context.Background(), db, 99)
	require.NoError(t, err)
	assert.Nil(t, prefs)

	prefs, err = ReadPreferences(context.Background(), nil, 99)
	require.NoError(t, err)
	assert.Nil(t, prefs)
	assert.NoError(t, mock.ExpectationsWereMet())
}
