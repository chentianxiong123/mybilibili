package comment

import (
	"context"
	"log"
	"math"
	"os"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/redis/go-redis/v9"
)

// commentRateLimiter 单用户每窗口期最多 N 次动作。
// 对齐旧版 isRateLimited/recordAction/getRemainingCount 的防刷语义。
//
// 窗口与上限都可以在运行时通过 configure 改（后台"安全设置"页可配），
// 改完立即对新请求生效，无需重启服务。
//
// 存储分两级：
//   - 注入/探测到 Redis 时，用 Lua 脚本在 Redis 里原子维护滑动窗口计数，
//     多副本共享同一份计数，重启不清零；
//   - 没有 Redis（或 Redis 报错）时降级到原来的进程内 map，并打一次 warning。
//
// 保留内存字段是为了 dev/测试可零依赖运行，也让限流在 Redis 抖动时仍能工作。
type commentRateLimiter struct {
	mu       sync.Mutex
	window   time.Duration
	maxCount int
	counts   map[int64][]time.Time

	redis     redisEvaler
	redisKey  string
	redisOnce sync.Once
	warnOnce  sync.Once
}

// redisEvaler 只依赖 Eval，便于用接口 mock 做单测；redis.UniversalClient 天然满足。
type redisEvaler interface {
	Eval(ctx context.Context, script string, keys []string, args ...interface{}) *redis.Cmd
}

// 滑动窗口：ZSET 里放窗口内的时间戳成员，先裁掉过期项再判断/写入。
// 整个判断+写入在 Lua 中完成，多副本并发不会各自放行一次。
const commentRecordLua = `
local key = KEYS[1]
local now = tonumber(ARGV[1])
local window = tonumber(ARGV[2])
local limit = tonumber(ARGV[3])
local member = ARGV[4]
redis.call('ZREMRANGEBYSCORE', key, 0, now - window)
local n = redis.call('ZCARD', key)
local ttl = math.ceil(window / 1000)
if n >= limit then
  redis.call('EXPIRE', key, ttl)
  return 1
end
redis.call('ZADD', key, now, member)
redis.call('EXPIRE', key, ttl)
return 0
`

const commentRemainingLua = `
local key = KEYS[1]
local now = tonumber(ARGV[1])
local window = tonumber(ARGV[2])
local limit = tonumber(ARGV[3])
redis.call('ZREMRANGEBYSCORE', key, 0, now - window)
local n = redis.call('ZCARD', key)
redis.call('EXPIRE', key, math.ceil(window / 1000))
local left = limit - n
if left < 0 then left = 0 end
return left
`

var commentSeq atomic.Uint64

func formatID(v int64) string { return strconv.FormatInt(v, 10) }

// newCommentRateLimiter 构造进程内 limiter。需要 Redis 时调用 SetRedis 注入，
// 或由 ensureRedisFromEnv 在第一次 record/remaining 时按 REDIS_ADDR 探测。
func newCommentRateLimiter(window time.Duration, maxCount int) *commentRateLimiter {
	return &commentRateLimiter{
		window:   window,
		maxCount: maxCount,
		counts:   make(map[int64][]time.Time),
	}
}

// SetRedis 注入分布式后端（生产/测试均可）；keyPrefix 区分评论与回复两个桶。
func (l *commentRateLimiter) SetRedis(c redisEvaler, keyPrefix string) {
	l.mu.Lock()
	l.redis = c
	l.redisKey = keyPrefix
	l.mu.Unlock()
}

// ensureRedisFromEnv 惰性探测 REDIS_ADDR，避免改动各服务启动装配。
// 探测失败只打一次 warning，之后固定走内存实现。
func (l *commentRateLimiter) ensureRedisFromEnv(ctx context.Context) redisEvaler {
	l.redisOnce.Do(func() {
		l.mu.Lock()
		alreadySet := l.redis != nil
		l.mu.Unlock()
		if alreadySet {
			return
		}
		addr := os.Getenv("REDIS_ADDR")
		if addr == "" {
			addr = "localhost:6379"
		}
		c := redis.NewClient(&redis.Options{Addr: addr, DialTimeout: 500 * time.Millisecond})
		ctx, cancel := context.WithTimeout(ctx, 600*time.Millisecond)
		defer cancel()
		if err := c.Ping(ctx).Err(); err != nil {
			_ = c.Close()
			l.warnOnce.Do(func() {
				log.Printf("WARN: comment rate limiter Redis %s 不可达，降级为进程内计数: %v", addr, err)
			})
			return
		}
		l.SetRedis(c, "comment:rate:default")
	})
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.redis
}

func (l *commentRateLimiter) backend() (redisEvaler, string, time.Duration, int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.redis, l.redisKey, l.window, l.maxCount
}

func (l *commentRateLimiter) warnRedisError(err error) {
	l.warnOnce.Do(func() {
		log.Printf("WARN: comment rate limiter Redis 出错，本次降级为进程内计数: %v", err)
	})
}

// configure 热更新窗口与上限。非法的入参会被忽略，保留原配置。
// 收紧上限时顺带按新窗口裁剪已有记录，避免旧窗口里的历史计数被误算成超限。
func (l *commentRateLimiter) configure(window time.Duration, maxCount int, now time.Time) {
	if window <= 0 || maxCount <= 0 {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.window == window && l.maxCount == maxCount {
		return
	}
	l.window = window
	l.maxCount = maxCount
	cutoff := now.Add(-window)
	for uid, times := range l.counts {
		kept := times[:0]
		for _, t := range times {
			if t.After(cutoff) {
				kept = append(kept, t)
			}
		}
		if len(kept) == 0 {
			delete(l.counts, uid)
			continue
		}
		l.counts[uid] = kept
	}
}

// int64FromUint64 安全转换计数器，溢出时钳到 MaxInt64（避免 gosec G115）。
func int64FromUint64(v uint64) int64 {
	if v > math.MaxInt64 {
		return math.MaxInt64
	}
	return int64(v)
}

// record 记录一次动作，返回是否超出频控上限。
func (l *commentRateLimiter) record(ctx context.Context, userID int64, now time.Time) bool {
	l.ensureRedisFromEnv(ctx)
	if c, key, window, limit := l.backend(); c != nil && limit > 0 && window > 0 {
		member := now.Format(time.RFC3339Nano) + "-" + formatID(userID) + "-" +
			formatID(int64FromUint64(commentSeq.Add(1)))
		res := c.Eval(ctx, commentRecordLua, []string{key + formatID(userID)},
			now.UnixMilli(), window.Milliseconds(), limit, member)
		if blocked, err := res.Int(); err == nil {
			return blocked == 1
		} else {
			l.warnRedisError(err)
			// Redis 出错时不能让攻击者无限发评论，落到本地计数继续限流。
		}
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	cutoff := now.Add(-l.window)
	times := l.counts[userID]
	kept := times[:0]
	for _, t := range times {
		if t.After(cutoff) {
			kept = append(kept, t)
		}
	}
	// 窗口内没有记录时直接删 key，避免 map 随用户数无限增长
	if len(kept) == 0 {
		delete(l.counts, userID)
	}
	if l.maxCount <= 0 || len(kept) >= l.maxCount {
		l.counts[userID] = kept
		return true
	}
	l.counts[userID] = append(kept, now)
	return false
}

// remaining 返回剩余可用次数。
func (l *commentRateLimiter) remaining(ctx context.Context, userID int64, now time.Time) int {
	l.ensureRedisFromEnv(ctx)
	if c, key, window, limit := l.backend(); c != nil && limit > 0 && window > 0 {
		res := c.Eval(ctx, commentRemainingLua, []string{key + formatID(userID)},
			now.UnixMilli(), window.Milliseconds(), limit)
		if left, err := res.Int(); err == nil {
			return left
		} else {
			l.warnRedisError(err)
		}
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	cutoff := now.Add(-l.window)
	times := l.counts[userID]
	kept := times[:0]
	for _, t := range times {
		if t.After(cutoff) {
			kept = append(kept, t)
		}
	}
	if len(kept) == 0 {
		delete(l.counts, userID)
	} else {
		l.counts[userID] = kept
	}
	r := l.maxCount - len(kept)
	if r < 0 {
		r = 0
	}
	return r
}
