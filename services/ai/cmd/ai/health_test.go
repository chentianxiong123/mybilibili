package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"mybilibili/pkg/observability"
)

// 验证 AI 健康端点对 DB 依赖失败的响应（成功格式保持不变）。
func TestHealthDependencyFailure(t *testing.T) {
	// 直接构造与 newHealthHandler 等价的失败依赖配置，避免依赖外部 DB。
	h := observability.NewHealthHandler(map[string]observability.HealthCheckFunc{
		"db": func(context.Context) error { return context.DeadlineExceeded },
	}, 0)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/health", nil))
	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("依赖失败应返回 503, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "degraded") || !strings.Contains(w.Body.String(), "db") {
		t.Fatalf("应标记失败依赖: %s", w.Body.String())
	}
}

func TestHealthAllHealthy(t *testing.T) {
	h := observability.NewHealthHandler(map[string]observability.HealthCheckFunc{
		"db": func(context.Context) error { return nil },
	}, 0)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/health", nil))
	if w.Code != http.StatusOK || w.Body.String() != `{"status":"ok"}` {
		t.Fatalf("健康时应保持原格式, got %d %s", w.Code, w.Body.String())
	}
}
