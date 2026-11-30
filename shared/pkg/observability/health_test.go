package observability

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
)

func TestHealthHandler_AllHealthyKeepsLegacyFormat(t *testing.T) {
	h := NewHealthHandler(map[string]HealthCheckFunc{
		"db":    func(context.Context) error { return nil },
		"redis": func(context.Context) error { return nil },
	}, time.Second)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/health", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", w.Code)
	}
	if w.Body.String() != `{"status":"ok"}` {
		t.Fatalf("成功响应格式必须保持原样, got %q", w.Body.String())
	}
}

func TestHealthHandler_DependencyFailureReturns503(t *testing.T) {
	h := NewHealthHandler(map[string]HealthCheckFunc{
		"db":    func(context.Context) error { return errors.New("dial tcp: connection refused") },
		"redis": func(context.Context) error { return nil },
	}, time.Second)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/health", nil))
	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("依赖失败必须返回 503, got %d", w.Code)
	}
	var body struct {
		Status       string            `json:"status"`
		Dependencies map[string]string `json:"dependencies"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("响应不是合法 JSON: %v (%s)", err, w.Body.String())
	}
	if body.Status != "degraded" {
		t.Fatalf("status 应为 degraded, got %q", body.Status)
	}
	if !strings.Contains(body.Dependencies["db"], "connection refused") {
		t.Fatalf("应包含失败原因, got %v", body.Dependencies)
	}
	if _, ok := body.Dependencies["redis"]; ok {
		t.Fatalf("健康依赖不应出现在 degraded 中: %v", body.Dependencies)
	}
}

func TestHealthHandler_Timeout(t *testing.T) {
	h := NewHealthHandler(map[string]HealthCheckFunc{
		"slow": func(ctx context.Context) error {
			<-ctx.Done() // 模拟挂死的依赖
			return nil
		},
	}, 50*time.Millisecond)
	start := time.Now()
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/health", nil))
	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("超时应返回 503, got %d", w.Code)
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("探测超时未生效: %v", elapsed)
	}
	if !strings.Contains(w.Body.String(), "slow") {
		t.Fatalf("应标记超时依赖: %s", w.Body.String())
	}
}

func TestSQLPingAndRedisPing(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.MonitorPingsOption(true))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	mock.ExpectPing()
	if err := SQLPing(db)(context.Background()); err != nil {
		t.Fatalf("db ping 应成功: %v", err)
	}
	mock.ExpectPing().WillReturnError(errors.New("db down"))
	if err := SQLPing(db)(context.Background()); err == nil {
		t.Fatal("db ping 失败应返回错误")
	}
	if err := SQLPing(nil)(context.Background()); err == nil {
		t.Fatal("未配置的 db 应返回错误")
	}

	mini, err := miniredis.Run()
	if err != nil {
		t.Fatal(err)
	}
	defer mini.Close()
	rdb := redis.NewClient(&redis.Options{Addr: mini.Addr()})
	defer rdb.Close()
	if err := RedisPing(rdb)(context.Background()); err != nil {
		t.Fatalf("redis ping 应成功: %v", err)
	}
	mini.Close()
	if err := RedisPing(rdb)(context.Background()); err == nil {
		t.Fatal("redis 关闭后 ping 应失败")
	}
	if err := RedisPing(nil)(context.Background()); err == nil {
		t.Fatal("未配置的 redis 应返回错误")
	}
}

func TestHealthHandler_NoChecksStaticOK(t *testing.T) {
	h := NewHealthHandler(nil, 0)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/health", nil))
	if w.Code != http.StatusOK || w.Body.String() != `{"status":"ok"}` {
		t.Fatalf("无依赖检查应保持静态 ok, got %d %s", w.Code, w.Body.String())
	}
}
