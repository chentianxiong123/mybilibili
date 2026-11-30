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
		"db": func(context.Context) error { return errors.New("dial tcp: refused") },
	}, 0)}
	mux := http.NewServeMux()
	mux.Handle("/health", app.healthH)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/health", nil))
	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("依赖失败应返回 503, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "degraded") || !strings.Contains(w.Body.String(), "db") {
		t.Fatalf("应标记失败依赖: %s", w.Body.String())
	}
}

func TestHealthAllHealthy(t *testing.T) {
	app := &App{healthH: observability.NewHealthHandler(map[string]observability.HealthCheckFunc{
		"db": func(context.Context) error { return nil },
	}, 0)}
	w := httptest.NewRecorder()
	app.healthH.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/health", nil))
	if w.Code != http.StatusOK || w.Body.String() != `{"status":"ok"}` {
		t.Fatalf("健康时应保持原格式, got %d %s", w.Code, w.Body.String())
	}
}
