package auth

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

// IPReputationStore IP 信誉分存储。
//
// 与 IPBlockStore（硬黑名单、fail-closed）刻意分开：信誉分是可恢复的信号，
// 只有持续恶意的来源才会被升级成 1 小时黑名单。存储异常时 Score 返回 100，
// 调用方据此放行——可用性优先，不能因为 Redis 抖动把正常用户挡在门外。
type IPReputationStore interface {
	// RecordAbuse 记一次恶意事件，按 kind 扣分；分数跌破阈值时内部升级为黑名单。
	RecordAbuse(ctx context.Context, ip, kind string) error
	// Score 返回当前有效分（含按空闲时长计算的衰减）；出错时返回满分 100 与错误。
	Score(ctx context.Context, ip string) (int, error)
}

const (
	ipReputationKeyPrefix = "auth:reputation:ip:"

	IPReputationInitialScore = 100
	// ipReputationWAFPenalty / ipReputationLoginPenalty 单次事件扣分。
	ipReputationWAFPenalty     = 20
	ipReputationLoginPenalty   = 10
	ipReputationDefaultPenalty = 20

	// ipReputationDecayPerHour 空闲满 1 小时回升 5 分，直至 100。
	ipReputationDecayPerHour = 5
	// ipReputationBlockThreshold 分数 ≤40 自动进黑名单。
	ipReputationBlockThreshold = 40
	// ipReputationBlockTTL 信誉升级触发的黑名单时长。
	ipReputationBlockTTL = time.Hour
	// ipReputationRecordTTL 信誉记录保留 24h：12 次衰减即可回满 100，
	// 超时后 key 自然消失等价于恢复初始分。
	ipReputationRecordTTL = 24 * time.Hour
)

// 恶意事件类型，供 WAF / 登录失败等调用方传入。
const (
	AbuseKindWAF          = "waf"
	AbuseKindLoginFailure = "login_failure"
)

var (
	ipReputationMu    sync.RWMutex
	ipReputationStore IPReputationStore
	ipReputationOnce  sync.Once // EnsureIPReputationStore 的连接探测只做一次
)

func SetIPReputationStore(s IPReputationStore) {
	ipReputationMu.Lock()
	ipReputationStore = s
	ipReputationMu.Unlock()
}

func CurrentIPReputationStore() IPReputationStore {
	ipReputationMu.RLock()
	defer ipReputationMu.RUnlock()
	return ipReputationStore
}

type ipReputationValue struct {
	Score          int   `json:"score"`
	LastEvent      int64 `json:"last_event"` // Unix 秒
	BlockTriggered bool  `json:"block_triggered"`
}

// effectiveIPReputation 计算"此刻"的有效分：每空闲满 1 小时 +5，封顶 100。
// 零值（未登记）视为初始分 100。
func effectiveIPReputation(v ipReputationValue, now time.Time) int {
	if v.LastEvent <= 0 && v.Score <= 0 {
		return IPReputationInitialScore
	}
	score := v.Score
	if v.LastEvent > 0 {
		idle := now.Sub(time.Unix(v.LastEvent, 0))
		if idle > 0 {
			steps := int(idle / time.Hour)
			score += steps * ipReputationDecayPerHour
		}
	}
	if score > IPReputationInitialScore {
		score = IPReputationInitialScore
	}
	if score < 0 {
		score = 0
	}
	return score
}

func ipReputationPenalty(kind string) int {
	switch kind {
	case AbuseKindLoginFailure:
		return ipReputationLoginPenalty
	case AbuseKindWAF:
		return ipReputationWAFPenalty
	default:
		return ipReputationDefaultPenalty
	}
}

// applyIPReputationAbuse 先衰减再扣分，返回更新后的记录与有效分。
func applyIPReputationAbuse(v ipReputationValue, kind string, now time.Time) (ipReputationValue, int) {
	// 用"扣分前"的有效分判断信誉是否已经恢复：恢复过就清除一次性封禁标记，
	// 这样下一次跌破阈值仍可重新升级；未恢复则保持标记避免重复写黑名单。
	before := effectiveIPReputation(v, now)
	score := before - ipReputationPenalty(kind)
	if score < 0 {
		score = 0
	}
	if score > IPReputationInitialScore {
		score = IPReputationInitialScore
	}
	updated := ipReputationValue{Score: score, LastEvent: now.Unix(), BlockTriggered: v.BlockTriggered}
	if before > ipReputationBlockThreshold {
		updated.BlockTriggered = false
	}
	return updated, score
}

// maybeBlockByReputation 分数跌破阈值时升级为 1 小时黑名单。
// BlockTriggered 是一次性标记：同一次低分区间内不重复写黑名单；
// 分数回升后标记清除，后续再次作恶可以重新触发。
func maybeBlockByReputation(ctx context.Context, ip string, v *ipReputationValue, score int) {
	if score > ipReputationBlockThreshold || v.BlockTriggered {
		return
	}
	st := EnsureIPBlockStore()
	if st == nil {
		return
	}
	if err := st.Block(ctx, ip, "reputation", time.Now().Add(ipReputationBlockTTL)); err != nil {
		log.Printf("auth: IP 信誉升级黑名单失败 ip=%s: %v", ip, err)
		return
	}
	v.BlockTriggered = true
}

// RedisIPReputationStore 生产实现：Redis 持久化，TTL 到期即视为满分。
type RedisIPReputationStore struct{ rdb redis.UniversalClient }

func NewRedisIPReputationStore(rdb redis.UniversalClient) *RedisIPReputationStore {
	return &RedisIPReputationStore{rdb: rdb}
}

func (s *RedisIPReputationStore) RecordAbuse(ctx context.Context, ip, kind string) error {
	if s == nil || s.rdb == nil {
		return nil
	}
	key, ok := normalizeIP(ip)
	if !ok {
		return &invalidIPError{ip: ip}
	}
	v := ipReputationValue{}
	raw, err := s.rdb.Get(ctx, ipReputationKeyPrefix+key).Bytes()
	if err != nil && err != redis.Nil {
		return err
	}
	if err == nil {
		if err := json.Unmarshal(raw, &v); err != nil {
			return err
		}
	}
	// GET+SET 非原子：极端并发下可能丢一次扣分。信誉是渐进信号，
	// 少算一次事件不影响最终封禁（后续事件仍会继续扣分），故不引入 Lua/WATCH 复杂度。
	updated, score := applyIPReputationAbuse(v, kind, time.Now())
	maybeBlockByReputation(ctx, key, &updated, score)
	payload, err := json.Marshal(updated)
	if err != nil {
		return err
	}
	return s.rdb.Set(ctx, ipReputationKeyPrefix+key, payload, ipReputationRecordTTL).Err()
}

func (s *RedisIPReputationStore) Score(ctx context.Context, ip string) (int, error) {
	if s == nil || s.rdb == nil {
		return IPReputationInitialScore, nil
	}
	key, ok := normalizeIP(ip)
	if !ok {
		return IPReputationInitialScore, &invalidIPError{ip: ip}
	}
	raw, err := s.rdb.Get(ctx, ipReputationKeyPrefix+key).Bytes()
	if err == redis.Nil {
		return IPReputationInitialScore, nil
	}
	if err != nil {
		return IPReputationInitialScore, err // fail-open
	}
	var v ipReputationValue
	if err := json.Unmarshal(raw, &v); err != nil {
		return IPReputationInitialScore, err
	}
	return effectiveIPReputation(v, time.Now()), nil
}

// MemIPReputationStore 无 Redis 时的进程内实现（dev/单实例/测试）。
type MemIPReputationStore struct {
	mu     sync.Mutex
	values map[string]ipReputationValue
}

func NewMemIPReputationStore() *MemIPReputationStore {
	return &MemIPReputationStore{values: make(map[string]ipReputationValue)}
}

func (m *MemIPReputationStore) RecordAbuse(ctx context.Context, ip, kind string) error {
	key, ok := normalizeIP(ip)
	if !ok {
		return &invalidIPError{ip: ip}
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	v := m.values[key]
	updated, score := applyIPReputationAbuse(v, kind, time.Now())
	maybeBlockByReputation(ctx, key, &updated, score)
	m.values[key] = updated
	return nil
}

func (m *MemIPReputationStore) Score(_ context.Context, ip string) (int, error) {
	key, ok := normalizeIP(ip)
	if !ok {
		return IPReputationInitialScore, &invalidIPError{ip: ip}
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	return effectiveIPReputation(m.values[key], time.Now()), nil
}

// EnsureIPReputationStore 首次使用时按 REDIS_ADDR 探测；不可达则降级为进程内。
// 已注入实现时完全尊重注入值（测试/自定义部署）。
func EnsureIPReputationStore() IPReputationStore {
	ipReputationOnce.Do(func() {
		if CurrentIPReputationStore() != nil {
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
			SetIPReputationStore(NewMemIPReputationStore())
			log.Printf("auth: IP 信誉库 Redis %s 不可达，降级为进程内: %v", addr, err)
			return
		}
		SetIPReputationStore(NewRedisIPReputationStore(c))
	})
	return CurrentIPReputationStore()
}

// RecordIPAbuse 供 WAF / 登录失败等安全组件调用。
// 空 IP 与存储错误一律静默放行：信誉是可用性优先的增强信号，不能影响主流程。
func RecordIPAbuse(ctx context.Context, ip, kind string) {
	if strings.TrimSpace(ip) == "" {
		return
	}
	st := EnsureIPReputationStore()
	if st == nil {
		return
	}
	if err := st.RecordAbuse(ctx, ip, kind); err != nil {
		log.Printf("auth: IP 信誉记录失败，放行 ip=%s: %v", ip, err)
	}
}

// IsIPReputationLow 供将来需要"按信誉处置"的调用点使用。
// 存储报错返回 false（fail-open）：与 IPBlockStore 的 fail-closed 不同，
// 信誉分只是信号，不能因 Redis 抖动拒绝正常请求。
func IsIPReputationLow(ctx context.Context, ip string) bool {
	if strings.TrimSpace(ip) == "" {
		return false
	}
	st := EnsureIPReputationStore()
	if st == nil {
		return false
	}
	score, err := st.Score(ctx, ip)
	if err != nil {
		return false
	}
	return score <= ipReputationBlockThreshold
}
