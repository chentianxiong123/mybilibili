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

func TestHealthDependencyFailure(t *testing.T) {
	app := &App{healthH: observability.NewHealthHandler(map[string]observability.HealthCheckFunc{
		"db":    func(context.Context) error { return errors.New("db down") },
		"redis": func(context.Context) error { return nil },
	}, 0)}
	for _, path := range []string{"/health", "/api/v1/health"} {
		w := httptest.NewRecorder()
		app.healthH.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		if w.Code != http.StatusServiceUnavailable {
			t.Errorf("%s: 依赖失败应返回 503, got %d", path, w.Code)
		}
		if !strings.Contains(w.Body.String(), "degraded") || !strings.Contains(w.Body.String(), "db") {
			t.Errorf("%s: 响应缺少失败依赖信息: %s", path, w.Body.String())
		}
	}
}

func TestHealthAllHealthy(t *testing.T) {
	app := &App{healthH: observability.NewHealthHandler(map[string]observability.HealthCheckFunc{
		"db":    func(context.Context) error { return nil },
		"redis": func(context.Context) error { return nil },
	}, 0)}
	w := httptest.NewRecorder()
	app.healthH.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/health", nil))
	if w.Code != http.StatusOK || w.Body.String() != `{"status":"ok"}` {
		t.Fatalf("健康时应保持原格式, got %d %s", w.Code, w.Body.String())
	}
}
