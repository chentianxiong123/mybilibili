package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"mybilibili/pkg/observability"
)

// 验证 Run 中挂载的 health handler 在依赖失败时返回 503 + degraded。
func TestHealthDependencyFailure(t *testing.T) {
	app := &App{healthH: observability.NewHealthHandler(map[string]observability.HealthCheckFunc{
		"db": func(context.Context) error { return errors.New("db unreachable") },
	}, 0)}

	mux := http.NewServeMux()
	mux.Handle("/health", app.healthH)
	mux.Handle("/api/v1/health", app.healthH)

	for _, path := range []string{"/health", "/api/v1/health"} {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		if w.Code != http.StatusServiceUnavailable {
			t.Errorf("%s: want 503, got %d (%s)", path, w.Code, w.Body.String())
		}
		if w.Body.String() == `{"status":"ok"}` {
			t.Errorf("%s: 依赖失败不应返回 ok", path)
		}
	}
}

func TestHealthAllHealthy(t *testing.T) {
	app := &App{healthH: observability.NewHealthHandler(map[string]observability.HealthCheckFunc{
		"db": func(context.Context) error { return nil },
	}, 0)}
	w := httptest.NewRecorder()
	app.healthH.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/health", nil))
	if w.Code != http.StatusOK || w.Body.String() != `{"status":"ok"}` {
		t.Fatalf("健康时应保持原格式, got %d %s", w.Code, w.Body.String())
	}
}
