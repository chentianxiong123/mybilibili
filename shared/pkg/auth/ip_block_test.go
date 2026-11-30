package auth

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func withIPBlockStore(t *testing.T, s IPBlockStore) {
	t.Helper()
	prev := CurrentIPBlockStore()
	SetIPBlockStore(s)
	t.Cleanup(func() { SetIPBlockStore(prev) })
}

func TestIPBlockStore_MemBlockUnblock(t *testing.T) {
	withIPBlockStore(t, NewMemIPBlockStore())
	st := CurrentIPBlockStore()
	ctx := context.Background()

	assert.False(t, IsIPBlocked(ctx, "203.0.113.7"))
	require.NoError(t, st.Block(ctx, "203.0.113.7", "spam", time.Time{}))
	assert.True(t, IsIPBlocked(ctx, "203.0.113.7"))
	// IPv4-mapped 写法归一后命中同一条
	assert.True(t, IsIPBlocked(ctx, "::ffff:203.0.113.7"))

	require.NoError(t, st.Unblock(ctx, "203.0.113.7"))
	assert.False(t, IsIPBlocked(ctx, "203.0.113.7"))
}

func TestIPBlockStore_MemExpiry(t *testing.T) {
	st := NewMemIPBlockStore()
	ctx := context.Background()
	require.NoError(t, st.Block(ctx, "198.51.100.9", "temporary", time.Now().Add(time.Second)))
	blocked, err := st.IsBlocked(ctx, "198.51.100.9")
	require.NoError(t, err)
	assert.True(t, blocked)

	time.Sleep(1100 * time.Millisecond)
	blocked, err = st.IsBlocked(ctx, "198.51.100.9")
	require.NoError(t, err)
	assert.False(t, blocked)
}

func TestIPBlockStore_InvalidIPRejected(t *testing.T) {
	st := NewMemIPBlockStore()
	ctx := context.Background()
	assert.Error(t, st.Block(ctx, "not-an-ip", "", time.Time{}))
	assert.Error(t, st.Unblock(ctx, "1.2.3.4/33"))
	blocked, err := st.IsBlocked(ctx, "not-an-ip")
	assert.Error(t, err)
	assert.False(t, blocked)
}

func TestIPBlockStore_RedisRoundTrip(t *testing.T) {
	mr, err := miniredis.Run()
	require.NoError(t, err)
	defer mr.Close()
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	defer rdb.Close()

	withIPBlockStore(t, NewRedisIPBlockStore(rdb))
	st := CurrentIPBlockStore()
	ctx := context.Background()

	require.NoError(t, st.Block(ctx, "192.0.2.44", "brute force", time.Now().Add(time.Hour)))
	assert.True(t, IsIPBlocked(ctx, "192.0.2.44"))
	require.NoError(t, st.Unblock(ctx, "192.0.2.44"))
	assert.False(t, IsIPBlocked(ctx, "192.0.2.44"))
}

func TestIPBlockStore_FailClosedOnStoreError(t *testing.T) {
	withIPBlockStore(t, errIPBlockStore{})
	assert.True(t, IsIPBlocked(context.Background(), "192.0.2.1"), "存储不可用必须 fail-closed")
}

type errIPBlockStore struct{}

func (errIPBlockStore) Block(context.Context, string, string, time.Time) error {
	return errors.New("down")
}
func (errIPBlockStore) Unblock(context.Context, string) error { return errors.New("down") }
func (errIPBlockStore) IsBlocked(context.Context, string) (bool, error) {
	return false, errors.New("down")
}

func TestClientIPFromRequest_UntrustedProxyIgnoresXFF(t *testing.T) {
	t.Setenv("TRUSTED_PROXIES", "")
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req.RemoteAddr = "203.0.113.10:1234"
	req.Header.Set("X-Forwarded-For", "10.0.0.1, 10.0.0.2")
	assert.Equal(t, "203.0.113.10", ClientIPFromRequest(req))
}

func TestClientIPFromRequest_TrustedProxySkipsSpoofedXFF(t *testing.T) {
	t.Setenv("TRUSTED_PROXIES", "10.0.0.0/8")
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req.RemoteAddr = "10.0.0.5:1234"
	// 左侧是客户端伪造的，右侧是网关追加的真实来源；必须从右往左取。
	req.Header.Set("X-Forwarded-For", "1.2.3.4, 203.0.113.20")
	assert.Equal(t, "203.0.113.20", ClientIPFromRequest(req))
}

func TestIdentityMiddleware_BlockedIPReturns403(t *testing.T) {
	withIPBlockStore(t, NewMemIPBlockStore())
	j := NewJWT("ip-block-test")
	tok, err := j.Generate(42)
	require.NoError(t, err)

	st := CurrentIPBlockStore()
	ctx := context.Background()
	require.NoError(t, st.Block(ctx, "192.0.2.77", "abuse", time.Time{}))

	mw := IdentityMiddleware(j)
	called := false
	inner := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { called = true })

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req.RemoteAddr = "192.0.2.77:5555"
	req.Header.Set("Authorization", "Bearer "+tok)
	rec := httptest.NewRecorder()
	mw(inner).ServeHTTP(rec, req)
	assert.Equal(t, http.StatusForbidden, rec.Code)
	assert.False(t, called, "命中黑名单时不应进入业务 handler")
}
