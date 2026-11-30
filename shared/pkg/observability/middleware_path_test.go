package observability

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/testutil"
)

func TestNormalizePath_GinFullPathTemplate(t *testing.T) {
	// gin 路由模板：动态段保持 :id 形态，不产生高基数标签。
	got := normalizePath("/api/v1/video/:id")
	if got != "/api/v1/video/:id" {
		t.Fatalf("gin 模板应原样保留, got %q", got)
	}
}

func TestNormalizePath_NumericIDsCollapsed(t *testing.T) {
	a := normalizePath("/api/v1/video/123")
	b := normalizePath("/api/v1/video/456")
	if a != b {
		t.Fatalf("数字 ID 应归一到同一 label: %q vs %q", a, b)
	}
	if want := "/api/v1/video/:id"; a != want {
		t.Fatalf("归一化结果应为 %q, got %q", want, a)
	}
}

func TestNormalizePath_UUIDAndHexCollapsed(t *testing.T) {
	cases := map[string]string{
		"/api/v1/video/550e8400-e29b-41d4-a716-446655440000": "/api/v1/video/:id",
		"/api/v1/video/ABCDEF1234567890":                     "/api/v1/video/:id",
		"/api/v1/video/123/detail":                           "/api/v1/video/:id/detail",
		"/api/v1/video/static":                               "/api/v1/video/static",
		"":                                                   "unknown",
	}
	for in, want := range cases {
		if got := normalizePath(in); got != want {
			t.Errorf("normalizePath(%q) = %q, want %q", in, got, want)
		}
	}
}

// TestGinObserveUsesFullPath 验证 gin 中间件把路由模板（而非原始 URL）传给指标，
// 两个不同 video ID 的请求最终只产生一个 path label 序列。
func TestGinObserveUsesFullPath(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(AccessLog())
	r.GET("/api/v1/video/:id", func(c *gin.Context) { c.String(200, "ok") })

	for _, id := range []string{"123", "456"} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/video/"+id, nil))
		if w.Code != 200 {
			t.Fatalf("unexpected status %d", w.Code)
		}
	}

	metric, err := httpRequestsTotal.GetMetricWithLabelValues("GET", "/api/v1/video/:id", "200")
	if err != nil {
		t.Fatalf("指标应使用路由模板 label: %v", err)
	}
	if got := testutil.ToFloat64(metric); got != 2 {
		t.Fatalf("两个请求应合并到同一序列, got %v", got)
	}
	// 原 URL 不应出现在任何序列里。
	families, err := httpRequestsTotal.GetMetricWithLabelValues("GET", "/api/v1/video/123", "200")
	if err == nil && testutil.ToFloat64(families) > 0 {
		t.Fatal("原始 URL 不应作为 label")
	}
}
