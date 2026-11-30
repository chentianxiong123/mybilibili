package search

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"mybilibili/search/internal/profile"
)

func hotRows(rows ...[]driver.Value) *sqlmock.Rows {
	cols := []string{"id", "user_id", "title", "cover_url", "view_count", "like_count",
		"comment_count", "created_at", "duration_seconds",
		"uid", "uname", "unick", "uavatar", "ulevel", "isVertical"}
	r := sqlmock.NewRows(cols)
	for _, row := range rows {
		r.AddRow(row...)
	}
	return r
}

func hotRow(id int64, title string) []driver.Value {
	return []driver.Value{id, int64(5), title, "http://cv", int64(100), int64(10), int64(2),
		time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC), int64(3600),
		int64(5), "user1", "昵称", "http://av", 4, 0}
}

func profileDoc(updatedAt string) string {
	return fmt.Sprintf(`{"id":"p1","user_id":42,"tags":["游戏"],"favorite_categories":[7,9],
		"category_weights":{"7":5,"9":2},"tag_weights":{"游戏":4},
		"watch_count":5,"like_count":2,"collect_count":1,"updated_at":%q}`, updatedAt)
}

func doWithUser(t *testing.T, h *Handler, path string, userID int64) *httptest.ResponseRecorder {
	t.Helper()
	mux := http.NewServeMux()
	h.Register(mux)
	req := httptest.NewRequest(http.MethodGet, path, nil)
	if userID > 0 {
		req.Header.Set("X-User-Id", fmt.Sprint(userID))
	}
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	return rr
}

func decodeRecommendList(t *testing.T, rr *httptest.ResponseRecorder) []map[string]interface{} {
	t.Helper()
	var resp struct {
		Code int                      `json:"code"`
		Data []map[string]interface{} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &resp))
	return resp.Data
}

func TestHandleForYou_PersonalizedByProfile(t *testing.T) {
	h, mock := newTestHandler(t)

	mock.ExpectQuery(`SELECT doc_json FROM jsonb_documents`).WithArgs("42").
		WillReturnRows(sqlmock.NewRows([]string{"doc_json"}).
			AddRow(profileDoc(time.Now().UTC().Format(time.RFC3339))))
	mock.ExpectQuery(`SELECT config_json FROM recommend_configs`).
		WillReturnRows(sqlmock.NewRows([]string{"config_json"}).
			AddRow(`{"personalized":true,"categoryBoost":2,"tagBoost":3,"topCategoryCount":2,"topTagCount":5}`))
	// 分类权重 7>9，因此 IN 顺序为 7,9；后面依次是 tag、categoryBoost、tagBoost、size。
	mock.ExpectQuery(`(?s)SELECT m\.id, m\.user_id.*m\.category_id IN.*video_tags.*ORDER BY`).
		WithArgs(int64(7), int64(9), "游戏", float64(2), float64(3), int32(10)).
		WillReturnRows(hotRows(hotRow(101, "个性化结果")))

	rr := doWithUser(t, h, "/api/v1/recommend/for-you?size=10", 42)
	assert.Equal(t, http.StatusOK, rr.Code)
	list := decodeRecommendList(t, rr)
	require.Len(t, list, 1)
	assert.Equal(t, "个性化结果", list[0]["title"])
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestHandleForYou_PersonalizedDisabledFallsBackToHot(t *testing.T) {
	h, mock := newTestHandler(t)

	mock.ExpectQuery(`SELECT doc_json FROM jsonb_documents`).WithArgs("42").
		WillReturnRows(sqlmock.NewRows([]string{"doc_json"}).
			AddRow(profileDoc(time.Now().UTC().Format(time.RFC3339))))
	mock.ExpectQuery(`SELECT config_json FROM recommend_configs`).
		WillReturnRows(sqlmock.NewRows([]string{"config_json"}).AddRow(`{"personalized":false}`))
	mock.ExpectQuery(`ORDER BY m.view_count DESC, m.like_count DESC`).WithArgs(int32(20)).
		WillReturnRows(hotRows(hotRow(202, "热度回退")))

	rr := doWithUser(t, h, "/api/v1/recommend/for-you", 42)
	require.Equal(t, http.StatusOK, rr.Code)
	list := decodeRecommendList(t, rr)
	require.Len(t, list, 1)
	assert.Equal(t, "热度回退", list[0]["title"])
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestHandleForYou_NoProfileFallsBackToHot(t *testing.T) {
	h, mock := newTestHandler(t)

	mock.ExpectQuery(`SELECT doc_json FROM jsonb_documents`).WithArgs("42").
		WillReturnError(sql.ErrNoRows)
	mock.ExpectQuery(`ORDER BY m.view_count DESC, m.like_count DESC`).WithArgs(int32(20)).
		WillReturnRows(hotRows(hotRow(303, "匿名热度")))

	rr := doWithUser(t, h, "/api/v1/recommend/for-you", 42)
	require.Equal(t, http.StatusOK, rr.Code)
	list := decodeRecommendList(t, rr)
	require.Len(t, list, 1)
	assert.Equal(t, "匿名热度", list[0]["title"])
	// 画像为空时不应读取配置，也不应发出个性化 SQL。
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestRecommendRelated_SameCategoryOrSharedTagsExcludesSelf(t *testing.T) {
	repo, mock := newMockRepo(t)
	ctx := context.Background()
	cols := []string{"id", "title", "description", "cover_url", "user_id", "category_id",
		"view_count", "like_count", "comment_count", "danmaku_count",
		"duration", "status", "upload_time",
		"uid", "uname", "unick", "uavatar", "ulevel", "isVertical"}
	rows := sqlmock.NewRows(cols).AddRow(77, "同分类相关", "", "", 5, 7,
		10, 1, 0, 0, "1:00", 3, "2026-11-01", 5, "u", "n", "a", 3, 0)
	mock.ExpectQuery(`(?s)SELECT m\.id, m\.title.*m\.id <> \$1.*video_tags.*LIMIT \$2`).
		WithArgs(int64(42), int32(5)).WillReturnRows(rows)

	list, err := repo.RecommendRelated(ctx, 42, 5)
	require.NoError(t, err)
	require.Len(t, list, 1)
	assert.Equal(t, int64(77), list[0]["id"])
	assert.Equal(t, int64(7), list[0]["category_id"])
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestParseRecommendParams_DefaultsAndOverrides(t *testing.T) {
	p := parseRecommendParams("")
	assert.True(t, p.Personalized)
	assert.Equal(t, float64(1), p.CategoryBoost)
	assert.Equal(t, float64(1), p.TagBoost)
	assert.Equal(t, 5, p.TopCategoryCount)
	assert.Equal(t, 10, p.TopTagCount)

	p = parseRecommendParams(`{"personalized":false,"categoryBoost":2.5,"tagBoost":0,"topCategoryCount":3,"topTagCount":99}`)
	assert.False(t, p.Personalized)
	assert.Equal(t, 2.5, p.CategoryBoost)
	assert.Equal(t, float64(1), p.TagBoost) // 非法 boost 回落默认值
	assert.Equal(t, 3, p.TopCategoryCount)
	assert.Equal(t, 99, p.TopTagCount)
}

func TestTopWeightedKeys_SortAndLimit(t *testing.T) {
	pref := &profile.Preferences{
		Tags:               []string{"游戏", "科技"},
		FavoriteCategories: []int64{7, 9},
		CategoryWeights:    map[string]int{"7": 5, "9": 2},
		TagWeights:         map[string]int{"游戏": 4, "科技": 1},
	}
	assert.Equal(t, []int64{7, 9}, topWeightedCategories(pref, 2))
	assert.Equal(t, []string{"游戏", "科技"}, topWeightedTags(pref, 2))
	assert.Nil(t, topWeightedCategories(pref, 0))
}
