package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"mybilibili/pkg/observability"
)

// 验证 /api/v1/bili/health 被 cmd 层拦截后，依赖失败返回 503。
func TestHealthDependencyFailure(t *testing.T) {
	app := &App{healthH: observability.NewHealthHandler(map[string]observability.HealthCheckFunc{
		"db": func(context.Context) error { return errors.New("db unreachable") },
	}, 0)}
	root := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/bili/health" {
			app.healthH.ServeHTTP(w, r)
			return
		}
		http.NotFound(w, r)
	})
	w := httptest.NewRecorder()
	root.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/bili/health", nil))
	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("依赖失败应返回 503, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "degraded") {
		t.Fatalf("应为 degraded: %s", w.Body.String())
	}
}

func TestHealthAllHealthy(t *testing.T) {
	app := &App{healthH: observability.NewHealthHandler(map[string]observability.HealthCheckFunc{
		"db": func(context.Context) error { return nil },
	}, 0)}
	w := httptest.NewRecorder()
	app.healthH.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/bili/health", nil))
	if w.Code != http.StatusOK || w.Body.String() != `{"status":"ok"}` {
		t.Fatalf("健康时应保持原格式, got %d %s", w.Code, w.Body.String())
	}
}
