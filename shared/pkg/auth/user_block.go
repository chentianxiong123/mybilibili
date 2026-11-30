package auth

import (
	"context"
	"strconv"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

// UserBlockStore 用户维度封禁名单。
//
// RevocationStore 只能按 jti 吊销单张令牌，封号时必须知道该用户所有已签发令牌的 jti，
// 这不现实。用户封禁改为按 uid 记录"封禁生效时间戳"：中间件验签后比对令牌签发时间，
// 早于封禁时间的令牌一律拒绝——无需枚举 jti，天然覆盖全部在线会话。
// 解封删除该键即可恢复。
type UserBlockStore interface {
	Block(ctx context.Context, userID int64, at time.Time) error
	Unblock(ctx context.Context, userID int64) error
	// BlockedAt 返回封禁时间；未封禁返回零值与 false。
	BlockedAt(ctx context.Context, userID int64) (time.Time, bool, error)
}

const userBlockKeyPrefix = "auth:blocked:user:"

var (
	userBlockMu    sync.RWMutex
	userBlockStore UserBlockStore
)

func SetUserBlockStore(s UserBlockStore) {
	userBlockMu.Lock()
	userBlockStore = s
	userBlockMu.Unlock()
}
func CurrentUserBlockStore() UserBlockStore {
	userBlockMu.RLock()
	defer userBlockMu.RUnlock()
	return userBlockStore
}

// RedisUserBlockStore 生产实现：Redis 持久化，TTL 内有效。
type RedisUserBlockStore struct{ rdb *redis.Client }

func NewRedisUserBlockStore(rdb *redis.Client) *RedisUserBlockStore {
	return &RedisUserBlockStore{rdb: rdb}
}

func (s *RedisUserBlockStore) Block(ctx context.Context, userID int64, at time.Time) error {
	if s == nil || s.rdb == nil {
		return nil
	}
	return s.rdb.Set(ctx, userBlockKeyPrefix+strconv.FormatInt(userID, 10), at.Unix(), 0).Err()
}

func (s *RedisUserBlockStore) Unblock(ctx context.Context, userID int64) error {
	if s == nil || s.rdb == nil {
		return nil
	}
	return s.rdb.Del(ctx, userBlockKeyPrefix+strconv.FormatInt(userID, 10)).Err()
}

func (s *RedisUserBlockStore) BlockedAt(ctx context.Context, userID int64) (time.Time, bool, error) {
	if s == nil || s.rdb == nil {
		return time.Time{}, false, nil
	}
	v, err := s.rdb.Get(ctx, userBlockKeyPrefix+strconv.FormatInt(userID, 10)).Int64()
	if err == redis.Nil {
		return time.Time{}, false, nil
	}
	if err != nil {
		return time.Time{}, false, err
	}
	return time.Unix(v, 0), true, nil
}

// MemUserBlockStore 无 Redis 时的进程内实现（单实例/dev/测试）。
type MemUserBlockStore struct {
	mu     sync.RWMutex
	blocks map[int64]time.Time
}

func NewMemUserBlockStore() *MemUserBlockStore {
	return &MemUserBlockStore{blocks: make(map[int64]time.Time)}
}

func (m *MemUserBlockStore) Block(_ context.Context, userID int64, at time.Time) error {
	m.mu.Lock()
	m.blocks[userID] = at
	m.mu.Unlock()
	return nil
}
func (m *MemUserBlockStore) Unblock(_ context.Context, userID int64) error {
	m.mu.Lock()
	delete(m.blocks, userID)
	m.mu.Unlock()
	return nil
}
func (m *MemUserBlockStore) BlockedAt(_ context.Context, userID int64) (time.Time, bool, error) {
	m.mu.RLock()
	at, ok := m.blocks[userID]
	m.mu.RUnlock()
	return at, ok, nil
}

// IsUserBlocked 供中间件调用。策略：fail-closed——存储不可用时拒绝（封禁是安全控制，
// 不可为了可用性让被封禁用户继续操作）。无 store 时保持兼容放行。
func IsUserBlocked(ctx context.Context, userID int64, issuedAt time.Time) bool {
	st := CurrentUserBlockStore()
	if st == nil {
		return false
	}
	at, blocked, err := st.BlockedAt(ctx, userID)
	if err != nil {
		return true // fail-closed
	}
	if !blocked {
		return false
	}
	// 令牌在封禁之前签发 → 拒绝；封禁之后新签发的令牌（理论上不该出现）放行
	return !issuedAt.After(at)
}
