package tracking

import (
	"context"
	"log"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

// IPLimiter 每 IP 每窗口最多 N 批上报。
//
// 与评论限流同思路：优先 Redis（多副本共享同一计数，原子 INCR + PEXPIRE），
// Redis 不可用/报错时降级到进程内固定窗口计数，并只打一次 warning。
// 埋点是旁路数据，失败宁可放行也不能拖垮主站；真正的滥用由窗口上限兜住。
const trackRateLua = `
local n = redis.call('INCR', KEYS[1])
if n == 1 then redis.call('PEXPIRE', KEYS[1], ARGV[1]) end
return n
`

const maxTrackedIPs = 10000

type redisEvaler interface {
	Eval(ctx context.Context, script string, keys []string, args ...interface{}) *redis.Cmd
}

type ipWindow struct {
	start time.Time
	count int
}

type IPLimiter struct {
	mu       sync.Mutex
	window   time.Duration
	limit    int
	counts   map[string]*ipWindow
	redis    redisEvaler
	prefix   string
	warnOnce sync.Once
}

func NewIPLimiter(window time.Duration, limit int) *IPLimiter {
	if window <= 0 {
		window = time.Minute
	}
	if limit <= 0 {
		limit = 60
	}
	return &IPLimiter{
		window: window,
		limit:  limit,
		counts: make(map[string]*ipWindow),
		prefix: "tracking:rate:",
	}
}

// SetRedis 注入共享计数后端；keyPrefix 隔离不同业务的限流桶。
func (l *IPLimiter) SetRedis(c redisEvaler) {
	l.mu.Lock()
	l.redis = c
	l.mu.Unlock()
}

func (l *IPLimiter) warn(err error) {
	l.warnOnce.Do(func() {
		log.Printf("WARN: tracking rate limiter Redis error, fallback to local counter: %v", err)
	})
}

// allow 返回 true 表示未超限。
func (l *IPLimiter) allow(ctx context.Context, ip string, now time.Time) bool {
	if ip == "" {
		ip = "unknown"
	}
	l.mu.Lock()
	evaler, prefix, window, limit := l.redis, l.prefix, l.window, l.limit
	l.mu.Unlock()

	if evaler != nil {
		res := evaler.Eval(ctx, trackRateLua, []string{prefix + ip}, window.Milliseconds())
		if n, err := res.Int(); err == nil {
			return n <= limit
		} else {
			l.warn(err)
		}
		// Redis 抖动时落到本地计数，避免攻击者借机绕过限流。
	}

	l.mu.Lock()
	defer l.mu.Unlock()
	if len(l.counts) > maxTrackedIPs {
		for key, w := range l.counts {
			if now.Sub(w.start) >= window {
				delete(l.counts, key)
			}
		}
	}
	w := l.counts[ip]
	if w == nil || now.Sub(w.start) >= window {
		w = &ipWindow{start: now}
		l.counts[ip] = w
	}
	if w.count >= limit {
		return false
	}
	w.count++
	return true
}
