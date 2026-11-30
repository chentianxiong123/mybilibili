package auth

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func withIPReputationStore(t *testing.T, s IPReputationStore) {
	t.Helper()
	prev := CurrentIPReputationStore()
	SetIPReputationStore(s)
	t.Cleanup(func() { SetIPReputationStore(prev) })
}

type countingIPBlockStore struct {
	*MemIPBlockStore
	calls int
}

func (s *countingIPBlockStore) Block(ctx context.Context, ip, reason string, at time.Time) error {
	s.calls++
	return s.MemIPBlockStore.Block(ctx, ip, reason, at)
}

func TestIPReputation_MemPenaltyUpgradeOnce(t *testing.T) {
	blocks := &countingIPBlockStore{MemIPBlockStore: NewMemIPBlockStore()}
	withIPBlockStore(t, blocks)
	st := NewMemIPReputationStore()
	withIPReputationStore(t, st)
	ctx := context.Background()
	ip := "203.0.113.7"

	score, err := st.Score(ctx, ip)
	require.NoError(t, err)
	assert.Equal(t, IPReputationInitialScore, score, "未登记的 IP 初始分 100")

	// WAF 每次 -20：100 → 80 → 60 → 40，第三次跌破阈值升级封禁。
	for i := 0; i < 2; i++ {
		require.NoError(t, st.RecordAbuse(ctx, ip, AbuseKindWAF))
	}
	score, err = st.Score(ctx, ip)
	require.NoError(t, err)
	assert.Equal(t, 60, score)
	assert.False(t, IsIPBlocked(ctx, ip))
	assert.Equal(t, 0, blocks.calls)

	require.NoError(t, st.RecordAbuse(ctx, ip, AbuseKindWAF))
	score, err = st.Score(ctx, ip)
	require.NoError(t, err)
	assert.Equal(t, ipReputationBlockThreshold, score)
	assert.True(t, IsIPBlocked(ctx, ip), "分数 ≤40 必须自动加入 IP 黑名单")
	assert.Equal(t, 1, blocks.calls)

	key, ok := normalizeIP(ip)
	require.True(t, ok)
	v := blocks.blocks[key]
	assert.Equal(t, "reputation", v.Reason)
	assert.InDelta(t, time.Now().Add(ipReputationBlockTTL).Unix(), v.ExpiresAt, 2)

	// 同一次低分区间继续命中：分数继续降，但黑名单不重复写。
	require.NoError(t, st.RecordAbuse(ctx, ip, AbuseKindWAF))
	score, err = st.Score(ctx, ip)
	require.NoError(t, err)
	assert.Equal(t, 20, score)
	assert.Equal(t, 1, blocks.calls, "一次性标记必须避免反复写黑名单")
}

func TestIPReputation_LoginFailurePenaltyAndDecay(t *testing.T) {
	withIPBlockStore(t, NewMemIPBlockStore())
	st := NewMemIPReputationStore()
	withIPReputationStore(t, st)
	ctx := context.Background()
	ip := "198.51.100.9"
	key, ok := normalizeIP(ip)
	require.True(t, ok)

	// 种子记录：40 分，3 小时前最后事件 → 有效分应回升 3×5=15。
	st.values[key] = ipReputationValue{Score: 40, LastEvent: time.Now().Add(-3 * time.Hour).Unix()}
	score, err := st.Score(ctx, ip)
	require.NoError(t, err)
	assert.Equal(t, 55, score, "空闲每满 1 小时 +5")

	// 先衰减再按登录失败 -10：55 → 45，未跌破阈值不封禁。
	require.NoError(t, st.RecordAbuse(ctx, ip, AbuseKindLoginFailure))
	score, err = st.Score(ctx, ip)
	require.NoError(t, err)
	assert.Equal(t, 45, score)
	assert.False(t, IsIPBlocked(ctx, ip))
	assert.False(t, IsIPReputationLow(ctx, ip))

	// 空闲 15 小时后回到满分并封顶。
	st.values[key] = ipReputationValue{Score: 30, LastEvent: time.Now().Add(-15 * time.Hour).Unix()}
	score, err = st.Score(ctx, ip)
	require.NoError(t, err)
	assert.Equal(t, IPReputationInitialScore, score)
}

func TestIPReputation_DecayClearsBlockMarker(t *testing.T) {
	blocks := &countingIPBlockStore{MemIPBlockStore: NewMemIPBlockStore()}
	withIPBlockStore(t, blocks)
	st := NewMemIPReputationStore()
	withIPReputationStore(t, st)
	ctx := context.Background()
	ip := "192.0.2.31"
	key, ok := normalizeIP(ip)
	require.True(t, ok)

	st.values[key] = ipReputationValue{Score: 40, LastEvent: time.Now().Add(-3 * time.Hour).Unix(), BlockTriggered: true}
	// 衰减 +15 → 55，再 -20 → 35，重新跌破阈值且标记已清除 → 再次封禁。
	require.NoError(t, st.RecordAbuse(ctx, ip, AbuseKindWAF))
	score, err := st.Score(ctx, ip)
	require.NoError(t, err)
	assert.Equal(t, 35, score)
	assert.Equal(t, 1, blocks.calls, "回升后再次作恶应可重新触发升级")
	assert.True(t, st.values[key].BlockTriggered)
}

type errIPReputationStore struct{}

func (errIPReputationStore) RecordAbuse(context.Context, string, string) error {
	return errors.New("reputation store down")
}
func (errIPReputationStore) Score(context.Context, string) (int, error) {
	return 100, errors.New("reputation store down")
}

func TestIPReputation_FailOpenOnStoreError(t *testing.T) {
	withIPBlockStore(t, NewMemIPBlockStore())
	withIPReputationStore(t, errIPReputationStore{})
	ctx := context.Background()
	ip := "203.0.113.100"

	assert.False(t, IsIPReputationLow(ctx, ip), "信誉查询出错必须放行（fail-open）")
	RecordIPAbuse(ctx, ip, AbuseKindWAF) // 不得 panic、不得影响主流程
	assert.False(t, IsIPBlocked(ctx, ip), "信誉存储不可用不应触发黑名单")

	score, err := CurrentIPReputationStore().Score(ctx, ip)
	require.Error(t, err)
	assert.Equal(t, IPReputationInitialScore, score, "出错时返回满分，天然 fail-open")
}

func TestIPReputation_InvalidIP(t *testing.T) {
	st := NewMemIPReputationStore()
	assert.Error(t, st.RecordAbuse(context.Background(), "not-an-ip", AbuseKindWAF))
	score, err := st.Score(context.Background(), "1.2.3.4/33")
	assert.Error(t, err)
	assert.Equal(t, IPReputationInitialScore, score)
}

func TestIPReputation_RedisRoundTripAndTTL(t *testing.T) {
	mr, err := miniredis.Run()
	require.NoError(t, err)
	defer mr.Close()
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	defer rdb.Close()

	withIPBlockStore(t, NewMemIPBlockStore())
	st := NewRedisIPReputationStore(rdb)
	withIPReputationStore(t, st)
	ctx := context.Background()
	ip := "192.0.2.44"

	for i := 0; i < 3; i++ {
		require.NoError(t, st.RecordAbuse(ctx, ip, AbuseKindWAF))
	}
	score, err := st.Score(ctx, ip)
	require.NoError(t, err)
	assert.Equal(t, ipReputationBlockThreshold, score)
	assert.True(t, IsIPBlocked(ctx, ip))

	key, ok := normalizeIP(ip)
	require.True(t, ok)
	ttl := mr.TTL(ipReputationKeyPrefix + key)
	assert.InDelta(t, ipReputationRecordTTL.Seconds(), ttl.Seconds(), 5)

	// miniredis 只推进自己的时钟，Go 进程的 time.Now() 不变；
	// 把存储里的 LastEvent 改写为 2 小时前，验证 Redis Score 路径同样按空闲时长衰减。
	rk := ipReputationKeyPrefix + key
	raw, err := rdb.Get(ctx, rk).Bytes()
	require.NoError(t, err)
	var v ipReputationValue
	require.NoError(t, json.Unmarshal(raw, &v))
	v.LastEvent = time.Now().Add(-2 * time.Hour).Unix()
	v.Score = 40
	v.BlockTriggered = false
	payload, err := json.Marshal(v)
	require.NoError(t, err)
	require.NoError(t, rdb.Set(ctx, rk, payload, ipReputationRecordTTL).Err())

	score, err = st.Score(ctx, ip)
	require.NoError(t, err)
	assert.Equal(t, 50, score)
}
