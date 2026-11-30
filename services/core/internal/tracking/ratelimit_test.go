package tracking

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
)

type fakeEval struct {
	vals  []int64
	err   error
	keys  []string
	calls int
}

func (f *fakeEval) Eval(_ context.Context, _ string, keys []string, _ ...interface{}) *redis.Cmd {
	f.calls++
	if len(keys) > 0 {
		f.keys = append(f.keys, keys...)
	}
	cmd := redis.NewCmd(context.Background())
	if len(f.vals) > 0 {
		v := f.vals[0]
		f.vals = f.vals[1:]
		cmd.SetVal(v)
		return cmd
	}
	cmd.SetErr(errors.New("redis down"))
	return cmd
}

func TestIPLimiterLocalWindow(t *testing.T) {
	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	l := NewIPLimiter(time.Minute, 2)
	require.True(t, l.allow(context.Background(), "1.1.1.1", now))
	require.True(t, l.allow(context.Background(), "1.1.1.1", now.Add(time.Second)))
	require.False(t, l.allow(context.Background(), "1.1.1.1", now.Add(2*time.Second)))
	// 另一个 IP 有独立配额。
	require.True(t, l.allow(context.Background(), "2.2.2.2", now))
	// 窗口滚过后重新放行。
	require.True(t, l.allow(context.Background(), "1.1.1.1", now.Add(time.Minute+time.Second)))
}

func TestIPLimiterRedis(t *testing.T) {
	now := time.Now()
	l := NewIPLimiter(time.Minute, 2)
	f := &fakeEval{vals: []int64{1, 2, 3}}
	l.SetRedis(f)
	require.True(t, l.allow(context.Background(), "3.3.3.3", now))
	require.True(t, l.allow(context.Background(), "3.3.3.3", now))
	require.False(t, l.allow(context.Background(), "3.3.3.3", now))
	require.Equal(t, 3, f.calls)
	for _, key := range f.keys {
		require.Equal(t, "tracking:rate:3.3.3.3", key)
	}
}

func TestIPLimiterRedisFailureFallsBackToLocal(t *testing.T) {
	now := time.Now()
	l := NewIPLimiter(time.Minute, 1)
	l.SetRedis(&fakeEval{err: errors.New("down")})
	require.True(t, l.allow(context.Background(), "4.4.4.4", now))
	require.False(t, l.allow(context.Background(), "4.4.4.4", now.Add(time.Second)))
}

func TestIPLimiterDefaults(t *testing.T) {
	l := NewIPLimiter(0, 0)
	require.Equal(t, time.Minute, l.window)
	require.Equal(t, 60, l.limit)
	// 空 IP 也归入同一个桶，不会绕过限流。
	require.True(t, l.allow(context.Background(), "", time.Now()))
}
