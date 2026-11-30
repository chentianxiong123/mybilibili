package comment

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeEvaler 只记录 Lua 调用并返回预设结果，覆盖 Redis 分支而不依赖真实实例。
type fakeEvaler struct {
	script string
	keys   []string
	args   []interface{}
	result interface{}
	err    error
}

func (f *fakeEvaler) Eval(_ context.Context, script string, keys []string, args ...interface{}) *redis.Cmd {
	f.script, f.keys, f.args = script, keys, args
	return redis.NewCmdResult(f.result, f.err)
}

func TestCommentRateLimiter_RedisRecordUsesLua(t *testing.T) {
	f := &fakeEvaler{result: int64(0)}
	l := newCommentRateLimiter(time.Minute, 3)
	l.SetRedis(f, "comment:rate:test:")

	now := time.Now()
	assert.False(t, l.record(context.Background(), 7, now))
	assert.Contains(t, f.script, "ZREMRANGEBYSCORE")
	assert.Contains(t, f.script, "ZADD")
	require.Len(t, f.keys, 1)
	assert.Equal(t, "comment:rate:test:7", f.keys[0])
	assert.Equal(t, now.UnixMilli(), f.args[0])
	assert.Equal(t, int64(60_000), f.args[1])
	assert.Equal(t, 3, f.args[2])
}

func TestCommentRateLimiter_RedisBlocked(t *testing.T) {
	f := &fakeEvaler{result: int64(1)}
	l := newCommentRateLimiter(time.Minute, 1)
	l.SetRedis(f, "comment:rate:test:")
	assert.True(t, l.record(context.Background(), 9, time.Now()), "Lua 返回 1 表示超限")
}

func TestCommentRateLimiter_RedisRemaining(t *testing.T) {
	f := &fakeEvaler{result: int64(2)}
	l := newCommentRateLimiter(time.Minute, 5)
	l.SetRedis(f, "comment:rate:test:")
	assert.Equal(t, 2, l.remaining(context.Background(), 9, time.Now()))
	assert.Contains(t, f.script, "ZCARD")
}

func TestCommentRateLimiter_RedisErrorFallsBackToMemory(t *testing.T) {
	f := &fakeEvaler{err: errors.New("redis down")}
	l := newCommentRateLimiter(time.Minute, 2)
	l.SetRedis(f, "comment:rate:test:")
	now := time.Now()
	assert.False(t, l.record(context.Background(), 1, now))
	assert.False(t, l.record(context.Background(), 1, now))
	assert.True(t, l.record(context.Background(), 1, now), "Redis 出错后本地桶仍需限流")
	assert.Equal(t, 0, l.remaining(context.Background(), 1, now))
}

func TestCommentService_SetRateLimitRedisUsesDistinctBuckets(t *testing.T) {
	f := &fakeEvaler{result: int64(0)}
	// 直接构造 service，避免触碰 DB。
	s := &CommentService{
		commentLimiter: newCommentRateLimiter(time.Minute, 3),
		replyLimiter:   newCommentRateLimiter(time.Minute, 3),
	}
	s.SetRateLimitRedis(f)
	s.commentLimiter.record(context.Background(), 1, time.Now())
	assert.Equal(t, "comment:rate:comment:1", f.keys[0])
	s.replyLimiter.record(context.Background(), 1, time.Now())
	assert.Equal(t, "comment:rate:reply:1", f.keys[0])
}
