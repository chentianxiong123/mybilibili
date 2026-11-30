package observability

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/nats-io/nats.go"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/redis/go-redis/v9"
)

// healthDependencyStatus 记录最近一次依赖检查结果（1=健康 0=失败），
// 供 Prometheus 告警规则直接判断依赖退化，不依赖额外 exporter。
var healthDependencyStatus = promauto.NewGaugeVec(prometheus.GaugeOpts{
	Name: "health_dependency_status",
	Help: "最近一次健康检查的依赖状态：1 健康，0 失败。",
}, []string{"dependency"})

// HealthCheckFunc 检查一个依赖是否健康；ctx 带探测超时，实现必须尊重 ctx。
type HealthCheckFunc func(ctx context.Context) error

// DefaultHealthTimeout 是健康检查的总超时。探针周期通常 10~20s，
// 2s 上限保证慢依赖不会拖慢/kubelet 探针超时导致误杀。
const DefaultHealthTimeout = 2 * time.Second

// HealthHandler 并行执行已注册的依赖检查：
//   - 全部通过：200 + {"status":"ok"}（与旧版探针/前端兼容的原有格式）；
//   - 任一失败：503 + {"status":"degraded","dependencies":{"name":"err",...}}。
//
// 未注册任何检查时退化为旧的静态 ok（便于没有外部依赖的服务直接使用）。
type HealthHandler struct {
	mu      sync.RWMutex
	checks  map[string]HealthCheckFunc
	timeout time.Duration
}

// NewHealthHandler 用给定依赖检查构造 handler；timeout <=0 时用 DefaultHealthTimeout。
func NewHealthHandler(checks map[string]HealthCheckFunc, timeout time.Duration) *HealthHandler {
	if timeout <= 0 {
		timeout = DefaultHealthTimeout
	}
	copyChecks := make(map[string]HealthCheckFunc, len(checks))
	for k, v := range checks {
		copyChecks[k] = v
	}
	return &HealthHandler{checks: copyChecks, timeout: timeout}
}

// SetCheck 注册/替换一个依赖检查（nil 表示移除）。用于服务启动时装配依赖。
func (h *HealthHandler) SetCheck(name string, fn HealthCheckFunc) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if fn == nil {
		delete(h.checks, name)
		return
	}
	h.checks[name] = fn
}

type dependencyResult struct {
	name string
	err  error
}

func (h *HealthHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.mu.RLock()
	checks := make(map[string]HealthCheckFunc, len(h.checks))
	for k, v := range h.checks {
		checks[k] = v
	}
	h.mu.RUnlock()

	w.Header().Set("Content-Type", "application/json")
	if len(checks) == 0 {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), h.timeout)
	defer cancel()

	results := make(chan dependencyResult, len(checks))
	for name, fn := range checks {
		go func(name string, fn HealthCheckFunc) {
			err := fn(ctx)
			if err == nil {
				err = ctx.Err() // 超时即使 fn 提前返回 nil 也视为失败
			}
			results <- dependencyResult{name: name, err: err}
		}(name, fn)
	}

	degraded := make(map[string]string)
	for range checks {
		res := <-results
		status := 1.0
		if res.err != nil {
			status = 0
			degraded[res.name] = res.err.Error()
		}
		healthDependencyStatus.WithLabelValues(res.name).Set(status)
	}

	if len(degraded) == 0 {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
		return
	}

	w.WriteHeader(http.StatusServiceUnavailable)
	body, err := json.Marshal(map[string]any{
		"status":       "degraded",
		"dependencies": degraded,
	})
	if err != nil { // 理论不可达，map[string]string 总能序列化
		_, _ = w.Write([]byte(`{"status":"degraded"}`))
		return
	}
	_, _ = w.Write(body)
}

// SQLPing 检查数据库连接（PingContext，尊重探测超时）。
func SQLPing(db *sql.DB) HealthCheckFunc {
	return func(ctx context.Context) error {
		if db == nil {
			return fmt.Errorf("db: not configured")
		}
		return db.PingContext(ctx)
	}
}

// RedisPing 检查 Redis 连通性（ Ping(ctx)）。
func RedisPing(rdb redis.UniversalClient) HealthCheckFunc {
	return func(ctx context.Context) error {
		if rdb == nil {
			return fmt.Errorf("redis: not configured")
		}
		return rdb.Ping(ctx).Err()
	}
}

// MinIOCheck 用 ListBuckets 做一次轻量带超时的 MinIO 探测（Bucket 列表只需一次 RTT）。
func MinIOCheck(client *minio.Client) HealthCheckFunc {
	return func(ctx context.Context) error {
		if client == nil {
			return fmt.Errorf("minio: not configured")
		}
		_, err := client.ListBuckets(ctx)
		return err
	}
}

// NATSCheck 检查 NATS 连接状态。
func NATSCheck(nc *nats.Conn) HealthCheckFunc {
	return func(ctx context.Context) error {
		if nc == nil {
			return fmt.Errorf("nats: not configured")
		}
		if status := nc.Status(); status != nats.CONNECTED {
			return fmt.Errorf("nats: %s", status.String())
		}
		return nil
	}
}
