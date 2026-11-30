package search

import (
	"context"
	"database/sql/driver"
	"encoding/json"
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func scoredHotRows(rows ...[]driver.Value) *sqlmock.Rows {
	cols := []string{"id", "user_id", "title", "cover_url", "view_count", "like_count",
		"comment_count", "created_at", "duration_seconds",
		"uid", "uname", "unick", "uavatar", "ulevel", "isVertical", "recall_score"}
	r := sqlmock.NewRows(cols)
	for _, row := range rows {
		r.AddRow(row...)
	}
	return r
}

func scoredHotRow(id int64, title string, views, likes int64, score float64) []driver.Value {
	return []driver.Value{id, int64(5), title, "http://cv", views, likes, int64(2),
		time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC), int64(3600),
		int64(5), "user1", "昵称", "http://av", 4, 0, score}
}

func TestRecommendContent_SameCategoryFirst(t *testing.T) {
	repo, mock := newMockRepo(t)
	// SQL 同时按分类/标题全文/共享标签召回，排序是 recall_score 优先。
	mock.ExpectQuery(`(?s)WITH src AS.*plainto_tsquery\('zh_cn'.*ORDER BY recall_score DESC, m\.view_count DESC.*LIMIT \$2`).
		WithArgs(int64(42), int64(10)).
		WillReturnRows(scoredHotRows(
			scoredHotRow(101, "同分类稿件", 100, 10, 1.5),
			scoredHotRow(102, "弱相关稿件", 1000, 100, 0.25),
		))

	list, err := repo.RecommendContent(context.Background(), 42, 10)
	require.NoError(t, err)
	require.Len(t, list, 2)
	assert.Equal(t, int64(101), list[0]["manuscript_id"])
	assert.Equal(t, "同分类稿件", list[0]["title"])
	assert.Equal(t, float64(1.5), list[0]["_recall_score"])
	assert.Equal(t, int64(102), list[1]["manuscript_id"])
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestRecommendCollaborative_SQLBounds(t *testing.T) {
	repo, mock := newMockRepo(t)
	mock.ExpectQuery(`(?s)WITH target AS.*peers AS.*LIMIT \$2.*scores AS.*LIMIT \$4.*s\.cf_score::float8.*LIMIT \$5`).
		WithArgs(int64(9), cfPeerLimit, int64(42), cfCandidateLimit, int64(10)).
		WillReturnRows(scoredHotRows(scoredHotRow(77, "协同命中", 50, 5, 6)))

	list, err := repo.RecommendCollaborative(context.Background(), 9, 42, 10)
	require.NoError(t, err)
	require.Len(t, list, 1)
	assert.Equal(t, int64(77), list[0]["manuscript_id"])
	assert.NoError(t, mock.ExpectationsWereMet())
}

func contentConfig(multiplier int, extra string) *sqlmock.Rows {
	cfg := `{"personalized":true,"candidateMultiplier":` + strconv.Itoa(multiplier) + `,"shuffleWindowSize":0` + extra + `}`
	return sqlmock.NewRows([]string{"config_json"}).AddRow(cfg)
}

func TestContentEndpoint_CollaborativeHitAndDedup(t *testing.T) {
	h, mock := newTestHandler(t)

	mock.ExpectQuery(`SELECT config_json FROM recommend_configs`).WillReturnRows(contentConfig(2, ""))
	mock.ExpectQuery(`(?s)WITH src AS.*LIMIT \$2`).
		WithArgs(int64(42), int64(20)).
		WillReturnRows(scoredHotRows(
			scoredHotRow(101, "内容召回", 200, 20, 1.5),
			scoredHotRow(102, "内容召回二", 100, 10, 0.5),
		))
	mock.ExpectQuery(`(?s)WITH target AS.*COUNT\(DISTINCT ui.user_id\)`).
		WithArgs(int64(9)).WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(4))
	mock.ExpectQuery(`(?s)WITH target AS.*peers AS.*s\.cf_score::float8`).
		WithArgs(int64(9), cfPeerLimit, int64(42), cfCandidateLimit, int64(20)).
		WillReturnRows(scoredHotRows(
			scoredHotRow(101, "重复稿件", 999, 99, 3), // 与内容召回重复 → 去重
			scoredHotRow(88, "协同命中", 60, 6, 2),
			scoredHotRow(89, "协同命中二", 50, 5, 1),
			scoredHotRow(90, "协同命中三", 40, 4, 0.5),
			scoredHotRow(91, "协同命中四", 30, 3, 0.25),
		))

	rr := doWithUser(t, h, "/api/v1/recommend/content/42?size=10", 9)
	require.Equal(t, http.StatusOK, rr.Code)
	list := decodeRecommendList(t, rr)
	require.Len(t, list, 6, "2 篇内容 + 5 篇协同，去重后应为 6 篇（101 只出现一次）")
	ids := make(map[int64]bool)
	for _, item := range list {
		id := manuscriptIDOf(item)
		assert.False(t, ids[id], "重复 manuscript_id: %d", id)
		ids[id] = true
		_, leaked := item["_recall_score"]
		assert.False(t, leaked, "内部召回分不应出现在响应中")
	}
	assert.True(t, ids[88], "协同结果必须进入最终列表")
	assert.True(t, ids[101], "内容召回结果必须进入最终列表")
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestContentEndpoint_TooFewSimilarUsers_DegradesToContent(t *testing.T) {
	h, mock := newTestHandler(t)

	mock.ExpectQuery(`SELECT config_json FROM recommend_configs`).WillReturnRows(contentConfig(1, ""))
	mock.ExpectQuery(`(?s)WITH src AS.*LIMIT \$2`).
		WithArgs(int64(42), int64(10)).
		WillReturnRows(scoredHotRows(scoredHotRow(101, "内容召回", 100, 10, 1)))
	mock.ExpectQuery(`(?s)WITH target AS.*COUNT\(DISTINCT ui.user_id\)`).
		WithArgs(int64(9)).WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))

	rr := doWithUser(t, h, "/api/v1/recommend/content/42?size=10", 9)
	require.Equal(t, http.StatusOK, rr.Code)
	list := decodeRecommendList(t, rr)
	require.Len(t, list, 1)
	assert.Equal(t, "内容召回", list[0]["title"])
	// 只有 1 个相似用户 → 不应发协同查询
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestContentEndpoint_TooFewCandidates_DegradesToContent(t *testing.T) {
	h, mock := newTestHandler(t)

	mock.ExpectQuery(`SELECT config_json FROM recommend_configs`).WillReturnRows(contentConfig(1, ""))
	mock.ExpectQuery(`(?s)WITH src AS.*LIMIT \$2`).
		WithArgs(int64(42), int64(10)).
		WillReturnRows(scoredHotRows(scoredHotRow(101, "内容召回", 100, 10, 1)))
	mock.ExpectQuery(`(?s)WITH target AS.*COUNT\(DISTINCT ui.user_id\)`).
		WithArgs(int64(9)).WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(6))
	mock.ExpectQuery(`(?s)WITH target AS.*peers AS.*s\.cf_score::float8`).
		WithArgs(int64(9), cfPeerLimit, int64(42), cfCandidateLimit, int64(10)).
		WillReturnRows(scoredHotRows(scoredHotRow(88, "稀疏协同", 10, 1, 1)))

	rr := doWithUser(t, h, "/api/v1/recommend/content/42?size=10", 9)
	require.Equal(t, http.StatusOK, rr.Code)
	list := decodeRecommendList(t, rr)
	require.Len(t, list, 1)
	assert.Equal(t, "内容召回", list[0]["title"], "候选不足 5 篇必须丢弃 CF 结果")
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestContentEndpoint_AllSparse_FallsBackToHot(t *testing.T) {
	h, mock := newTestHandler(t)

	mock.ExpectQuery(`SELECT config_json FROM recommend_configs`).WillReturnRows(contentConfig(1, ""))
	mock.ExpectQuery(`(?s)WITH src AS.*LIMIT \$2`).WillReturnRows(scoredHotRows())
	mock.ExpectQuery(`(?s)WITH target AS.*COUNT\(DISTINCT ui.user_id\)`).
		WithArgs(int64(9)).WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	mock.ExpectQuery(`ORDER BY m.view_count DESC, m.like_count DESC LIMIT`).
		WithArgs(int64(10)).WillReturnRows(hotRows(hotRow(777, "热度兜底")))

	rr := doWithUser(t, h, "/api/v1/recommend/content/42?size=10", 9)
	require.Equal(t, http.StatusOK, rr.Code)
	list := decodeRecommendList(t, rr)
	require.Len(t, list, 1)
	assert.Equal(t, "热度兜底", list[0]["title"])
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestRelatedLoggedIn_MergesCollaborative(t *testing.T) {
	h, mock := newTestHandler(t)

	mock.ExpectQuery(`SELECT config_json FROM recommend_configs`).WillReturnRows(contentConfig(1, ""))
	mock.ExpectQuery(`(?s)WITH src AS.*LIMIT \$2`).
		WithArgs(int64(42), int64(10)).
		WillReturnRows(scoredHotRows(scoredHotRow(101, "内容相似", 100, 10, 1)))
	mock.ExpectQuery(`(?s)WITH target AS.*COUNT\(DISTINCT ui.user_id\)`).
		WithArgs(int64(9)).WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(3))
	mock.ExpectQuery(`(?s)WITH target AS.*peers AS.*s\.cf_score::float8`).
		WithArgs(int64(9), cfPeerLimit, int64(42), cfCandidateLimit, int64(10)).
		WillReturnRows(scoredHotRows(
			scoredHotRow(88, "协同一", 50, 5, 4), scoredHotRow(89, "协同二", 40, 4, 3),
			scoredHotRow(90, "协同三", 30, 3, 2), scoredHotRow(91, "协同四", 20, 2, 1),
			scoredHotRow(92, "协同五", 10, 1, 0.5),
		))

	rr := doWithUser(t, h, "/api/v1/recommend/related/42?size=10", 9)
	require.Equal(t, http.StatusOK, rr.Code)
	list := decodeRecommendList(t, rr)
	require.Len(t, list, 6)
	assert.Contains(t, ids2(list), int64(88), "CF 结果应进入 related 最终列表")
	assert.Equal(t, int64(101), manuscriptIDOf(list[0]), "热度归一化后高热度内容仍可排在首位")
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestPersonalizedFalse_NoPersonalizedQueries(t *testing.T) {
	h, mock := newTestHandler(t)

	mock.ExpectQuery(`SELECT doc_json FROM jsonb_documents`).WithArgs("42").
		WillReturnRows(sqlmock.NewRows([]string{"doc_json"}).
			AddRow(profileDoc(time.Now().UTC().Format(time.RFC3339))))
	mock.ExpectQuery(`SELECT config_json FROM recommend_configs`).
		WillReturnRows(sqlmock.NewRows([]string{"config_json"}).
			AddRow(`{"personalized":false,"enableCF":true,"candidateMultiplier":5}`))
	mock.ExpectQuery(`ORDER BY m.view_count DESC, m.like_count DESC LIMIT`).
		WithArgs(int64(20)).WillReturnRows(hotRows(hotRow(202, "热度回退")))

	rr := doWithUser(t, h, "/api/v1/recommend/for-you?size=20", 42)
	require.Equal(t, http.StatusOK, rr.Code)
	list := decodeRecommendList(t, rr)
	require.Len(t, list, 1)
	assert.Equal(t, "热度回退", list[0]["title"])
	// 没有画像加权 SQL、没有 CF SQL：personalized=false 完全走热度。
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestMergeRecallGroups_DedupeAndHeatNormalization(t *testing.T) {
	content := []map[string]interface{}{
		{"manuscript_id": int64(1), "title": "a", "view_count": int64(10), "like_count": int64(1), "_recall_score": 2.0},
		{"manuscript_id": int64(2), "title": "b", "view_count": int64(1000), "like_count": int64(100), "_recall_score": 1.0},
	}
	cf := []map[string]interface{}{
		{"manuscript_id": int64(1), "title": "a(dup)", "view_count": int64(99999), "_recall_score": 9.0},
		{"manuscript_id": int64(3), "title": "c", "view_count": int64(500), "like_count": int64(50), "_recall_score": 0.5},
	}
	merged := mergeRecallGroups(content, cf)
	require.Len(t, merged, 3)
	// 先出现的召回源胜出：id=1 保留内容召回的标题，不被 CF 覆盖。
	for _, item := range merged {
		if manuscriptIDOf(item) == 1 {
			assert.Equal(t, "a", item["title"])
		}
		_, leaked := item["_recall_score"]
		assert.False(t, leaked)
	}
	assert.Equal(t, []int64{1, 2, 3}, ids2(merged), "召回分归一化 + 热度归一化后的优先级")
}

func TestParseRecommendParams_NewFields(t *testing.T) {
	p := parseRecommendParams("")
	assert.Equal(t, 1, p.CandidateMultiplier)
	assert.Equal(t, 0, p.ShuffleWindowSize)
	assert.False(t, p.EnableCF)

	p = parseRecommendParams(`{"candidateMultiplier":3,"shuffleWindowSize":5,"enableCF":true}`)
	assert.Equal(t, 3, p.CandidateMultiplier)
	assert.Equal(t, 5, p.ShuffleWindowSize)
	assert.True(t, p.EnableCF)

	p = parseRecommendParams(`{"candidateMultiplier":0,"shuffleWindowSize":-1}`)
	assert.Equal(t, 1, p.CandidateMultiplier)
	assert.Equal(t, 0, p.ShuffleWindowSize)
}

func TestCandidatePoolSizeAndShuffle(t *testing.T) {
	assert.Equal(t, 10, candidatePoolSize(10, 1))
	assert.Equal(t, 30, candidatePoolSize(10, 3))
	assert.Equal(t, 50, candidatePoolSize(10, 99), "召回池上限 50")
	assert.Equal(t, 10, candidatePoolSize(10, 0))

	list := []map[string]interface{}{
		{"manuscript_id": int64(1)}, {"manuscript_id": int64(2)},
		{"manuscript_id": int64(3)}, {"manuscript_id": int64(4)},
	}
	shuffled := rankAndTrim(append([]map[string]interface{}(nil), list...), 4, 4)
	require.Len(t, shuffled, 4)
	ids := make([]int64, 0, 4)
	for _, item := range shuffled {
		ids = append(ids, manuscriptIDOf(item))
	}
	assert.ElementsMatch(t, []int64{1, 2, 3, 4}, ids, "轮转只换顺序，不丢结果")
	assert.Equal(t, ids, ids2(rankAndTrim(append([]map[string]interface{}(nil), list...), 4, 4)), "轮转必须可复现")
	assert.Equal(t, []int64{1, 2, 3, 4}, ids2(rankAndTrim(append([]map[string]interface{}(nil), list...), 4, 0)))
}

func ids2(list []map[string]interface{}) []int64 {
	out := make([]int64, 0, len(list))
	for _, item := range list {
		out = append(out, manuscriptIDOf(item))
	}
	return out
}

func TestContentHandler_Validation(t *testing.T) {
	h, _ := newTestHandler(t)

	rr := do(t, h, http.MethodPost, "/api/v1/recommend/content/0", "")
	assert.Equal(t, http.StatusBadRequest, rr.Code)

	rr = do(t, h, http.MethodPut, "/api/v1/recommend/content/1", "")
	assert.Equal(t, http.StatusMethodNotAllowed, rr.Code)

	rr = do(t, h, http.MethodPost, "/api/v1/recommend/content/not-a-number", "")
	assert.Equal(t, http.StatusBadRequest, rr.Code)
}

func TestContentHandler_PostBodySize(t *testing.T) {
	h, mock := newTestHandler(t)

	mock.ExpectQuery(`SELECT config_json FROM recommend_configs`).WillReturnRows(contentConfig(1, ""))
	mock.ExpectQuery(`(?s)WITH src AS.*LIMIT \$2`).
		WithArgs(int64(42), int64(7)).
		WillReturnRows(scoredHotRows(scoredHotRow(101, "POST body size", 100, 10, 1)))

	var resp struct {
		Code int                      `json:"code"`
		Data []map[string]interface{} `json:"data"`
	}
	rr := do(t, h, http.MethodPost, "/api/v1/recommend/content/42", `{"size":7}`)
	require.Equal(t, http.StatusOK, rr.Code)
	require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &resp))
	require.Len(t, resp.Data, 1)
	assert.Equal(t, "POST body size", resp.Data[0]["title"])
	assert.NoError(t, mock.ExpectationsWereMet())
}
