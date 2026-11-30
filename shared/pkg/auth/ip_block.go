package auth

import (
	"context"
	"encoding/json"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

// IPBlockStore IP 维度黑名单。
//
// 与 UserBlockStore 分开：用户封禁按 uid 拦已签发令牌，IP 封禁拦的是匿名/伪造身份
// 也能发起的请求（刷登录、刷评论、爬取）。存储不可用时 IsIPBlocked 走 fail-closed，
// 因为黑名单是安全控制，不能因为 Redis 抖动就放行被封禁来源。
type IPBlockStore interface {
	// Block 封禁 ip。expiresAt 为零值表示永久；reason 仅用于审计/展示。
	Block(ctx context.Context, ip, reason string, expiresAt time.Time) error
	Unblock(ctx context.Context, ip string) error
	// IsBlocked 判断 ip 是否命中；第二个返回值为存储错误（调用方 fail-closed）。
	IsBlocked(ctx context.Context, ip string) (bool, error)
}

const ipBlockKeyPrefix = "auth:blocked:ip:"

var (
	ipBlockMu    sync.RWMutex
	ipBlockStore IPBlockStore
	ipBlockOnce  sync.Once // EnsureIPBlockStore 的连接探测只做一次
)

func SetIPBlockStore(s IPBlockStore) {
	ipBlockMu.Lock()
	ipBlockStore = s
	ipBlockMu.Unlock()
}

func CurrentIPBlockStore() IPBlockStore {
	ipBlockMu.RLock()
	defer ipBlockMu.RUnlock()
	return ipBlockStore
}

// normalizeIP 把 IP 归一到规范字面量（IPv4-mapped IPv6 折叠成 IPv4），
// 避免同一个地址用不同写法登记两次而绕过黑名单。非 IP 一律拒绝登记。
func normalizeIP(ip string) (string, bool) {
	ip = strings.TrimSpace(ip)
	parsed := net.ParseIP(ip)
	if parsed == nil {
		return "", false
	}
	return parsed.String(), true
}

type ipBlockValue struct {
	Reason    string `json:"reason"`
	ExpiresAt int64  `json:"expires_at"` // Unix 秒；0 = 永久
}

// RedisIPBlockStore 生产实现：Redis 持久化，TTL 自动过期。
type RedisIPBlockStore struct{ rdb redis.UniversalClient }

func NewRedisIPBlockStore(rdb redis.UniversalClient) *RedisIPBlockStore {
	return &RedisIPBlockStore{rdb: rdb}
}

func (s *RedisIPBlockStore) Block(ctx context.Context, ip, reason string, expiresAt time.Time) error {
	if s == nil || s.rdb == nil {
		return nil
	}
	key, ok := normalizeIP(ip)
	if !ok {
		return &invalidIPError{ip: ip}
	}
	v := ipBlockValue{Reason: reason}
	if !expiresAt.IsZero() {
		v.ExpiresAt = expiresAt.Unix()
	}
	payload, err := json.Marshal(v)
	if err != nil {
		return err
	}
	var ttl time.Duration
	if !expiresAt.IsZero() {
		ttl = time.Until(expiresAt)
		if ttl <= 0 {
			// 已过期的时间点：不写入有效封禁，直接当作解封。
			return s.Unblock(ctx, ip)
		}
	}
	return s.rdb.Set(ctx, ipBlockKeyPrefix+key, payload, ttl).Err()
}

func (s *RedisIPBlockStore) Unblock(ctx context.Context, ip string) error {
	if s == nil || s.rdb == nil {
		return nil
	}
	key, ok := normalizeIP(ip)
	if !ok {
		return &invalidIPError{ip: ip}
	}
	return s.rdb.Del(ctx, ipBlockKeyPrefix+key).Err()
}

func (s *RedisIPBlockStore) IsBlocked(ctx context.Context, ip string) (bool, error) {
	if s == nil || s.rdb == nil {
		return false, nil
	}
	key, ok := normalizeIP(ip)
	if !ok {
		return false, &invalidIPError{ip: ip}
	}
	raw, err := s.rdb.Get(ctx, ipBlockKeyPrefix+key).Bytes()
	if err == redis.Nil {
		return false, nil
	}
	if err != nil {
		return true, err // fail-closed
	}
	var v ipBlockValue
	if err := json.Unmarshal(raw, &v); err != nil {
		return true, err
	}
	if v.ExpiresAt > 0 && time.Now().Unix() >= v.ExpiresAt {
		return false, nil
	}
	return true, nil
}

type invalidIPError struct{ ip string }

func (e *invalidIPError) Error() string { return "invalid ip: " + e.ip }

// MemIPBlockStore 无 Redis 时的进程内实现（dev/单实例/测试）。
type MemIPBlockStore struct {
	mu     sync.RWMutex
	blocks map[string]ipBlockValue
}

func NewMemIPBlockStore() *MemIPBlockStore {
	return &MemIPBlockStore{blocks: make(map[string]ipBlockValue)}
}

func (m *MemIPBlockStore) Block(_ context.Context, ip, reason string, expiresAt time.Time) error {
	key, ok := normalizeIP(ip)
	if !ok {
		return &invalidIPError{ip: ip}
	}
	v := ipBlockValue{Reason: reason}
	if !expiresAt.IsZero() {
		v.ExpiresAt = expiresAt.Unix()
	}
	m.mu.Lock()
	m.blocks[key] = v
	m.mu.Unlock()
	return nil
}

func (m *MemIPBlockStore) Unblock(_ context.Context, ip string) error {
	key, ok := normalizeIP(ip)
	if !ok {
		return &invalidIPError{ip: ip}
	}
	m.mu.Lock()
	delete(m.blocks, key)
	m.mu.Unlock()
	return nil
}

func (m *MemIPBlockStore) IsBlocked(_ context.Context, ip string) (bool, error) {
	key, ok := normalizeIP(ip)
	if !ok {
		return false, &invalidIPError{ip: ip}
	}
	m.mu.RLock()
	v, found := m.blocks[key]
	m.mu.RUnlock()
	if !found {
		return false, nil
	}
	if v.ExpiresAt > 0 && time.Now().Unix() >= v.ExpiresAt {
		m.mu.Lock()
		delete(m.blocks, key)
		m.mu.Unlock()
		return false, nil
	}
	return true, nil
}

// EnsureIPBlockStore 在首次需要时探测 REDIS_ADDR：可达则注册 Redis store，
// 不可达则降级为进程内并打 warning。用 sync.Once 避免每个请求都建连接。
// 若调用方已通过 SetIPBlockStore 注入实现，则完全尊重注入值。
func EnsureIPBlockStore() IPBlockStore {
	ipBlockOnce.Do(func() {
		if CurrentIPBlockStore() != nil {
			return
		}
		addr := os.Getenv("REDIS_ADDR")
		if addr == "" {
			addr = "localhost:6379"
		}
		c := redis.NewClient(&redis.Options{Addr: addr, DialTimeout: 500 * time.Millisecond})
		ctx, cancel := context.WithTimeout(context.Background(), 600*time.Millisecond)
		defer cancel()
		if err := c.Ping(ctx).Err(); err != nil {
			SetIPBlockStore(NewMemIPBlockStore())
			log.Printf("auth: IP 黑名单 Redis %s 不可达，降级为进程内: %v", addr, err)
			return
		}
		SetIPBlockStore(NewRedisIPBlockStore(c))
	})
	return CurrentIPBlockStore()
}

// IsIPBlocked 供中间件调用。空 IP（无法判定来源）不拦，其余情况：
// 未注册 store 时放行以兼容未接入黑名单的存量测试；存储报错一律 fail-closed。
func IsIPBlocked(ctx context.Context, ip string) bool {
	if strings.TrimSpace(ip) == "" {
		return false
	}
	st := EnsureIPBlockStore()
	if st == nil {
		return false
	}
	blocked, err := st.IsBlocked(ctx, ip)
	if err != nil {
		return true
	}
	return blocked
}

// ClientIPFromRequest 按可信代理策略取客户端 IP。
// 默认只认 RemoteAddr；只有直连 peer（RemoteAddr）落在 TRUSTED_PROXIES 里时，
// 才从右往左跳过可信代理取 XFF 中第一个不可信地址。这样客户端自己伪造的
// 左侧 XFF 项不会被采信（与 admin 包审计日志取 IP 的策略一致）。
func ClientIPFromRequest(r *http.Request) string {
	if r == nil {
		return ""
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil || host == "" {
		host = strings.TrimSpace(r.RemoteAddr)
	}
	trusted := ipParseTrustedProxies(os.Getenv("TRUSTED_PROXIES"))
	if len(trusted) == 0 || !ipTrusted(host, trusted) {
		if norm, ok := normalizeIP(host); ok {
			return norm
		}
		return host
	}
	parts := strings.Split(r.Header.Get("X-Forwarded-For"), ",")
	for i := len(parts) - 1; i >= 0; i-- {
		candidate := strings.TrimSpace(parts[i])
		if candidate == "" || ipTrusted(candidate, trusted) {
			continue
		}
		if norm, ok := normalizeIP(candidate); ok {
			return norm
		}
	}
	if norm, ok := normalizeIP(host); ok {
		return norm
	}
	return host
}

func ipParseTrustedProxies(raw string) []*net.IPNet {
	var out []*net.IPNet
	for _, part := range strings.Split(raw, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if strings.Contains(part, "/") {
			if _, n, err := net.ParseCIDR(part); err == nil {
				out = append(out, n)
			}
			continue
		}
		if ip := net.ParseIP(part); ip != nil {
			bits := 128
			if ip.To4() != nil {
				bits = 32
			}
			out = append(out, &net.IPNet{IP: ip, Mask: net.CIDRMask(bits, bits)})
		}
	}
	return out
}

func ipTrusted(ip string, trusted []*net.IPNet) bool {
	parsed := net.ParseIP(ip)
	if parsed == nil {
		return false
	}
	for _, n := range trusted {
		if n.Contains(parsed) {
			return true
		}
	}
	return false
}
