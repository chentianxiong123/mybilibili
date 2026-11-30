package observability

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func newCORSRouter(t *testing.T, allowed string) *gin.Engine {
	t.Helper()
	t.Setenv("ALLOWED_ORIGINS", allowed)
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(CORSMiddleware())
	r.GET("/ping", func(c *gin.Context) { c.String(200, "pong") })
	return r
}

func TestCORS_RejectsUnknownOriginOnPreflight(t *testing.T) {
	r := newCORSRouter(t, "https://trusted.example.com")
	req := httptest.NewRequest(http.MethodOptions, "/ping", nil)
	req.Header.Set("Origin", "https://evil.example.com")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("未命中白名单的预检应被拒, got %d", w.Code)
	}
	if w.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatal("被拒请求不应下发 CORS 头")
	}
}

func TestCORS_AllowsTrustedOrigin(t *testing.T) {
	r := newCORSRouter(t, "https://trusted.example.com")
	req := httptest.NewRequest(http.MethodOptions, "/ping", nil)
	req.Header.Set("Origin", "https://trusted.example.com")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusNoContent {
		t.Fatalf("白名单预检应通过, got %d", w.Code)
	}
	if w.Header().Get("Access-Control-Allow-Origin") != "https://trusted.example.com" {
		t.Fatalf("CORS 头错误: %q", w.Header().Get("Access-Control-Allow-Origin"))
	}
	if w.Header().Get("Access-Control-Allow-Credentials") != "true" {
		t.Fatal("白名单源应允许携带凭证")
	}
}

func TestCORS_WildcardNeverCombinesWithCredentials(t *testing.T) {
	r := newCORSRouter(t, "*")
	req := httptest.NewRequest(http.MethodOptions, "/ping", nil)
	req.Header.Set("Origin", "https://any.example.com")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Header().Get("Access-Control-Allow-Origin") != "*" {
		t.Fatalf("通配应下发 *, got %q", w.Header().Get("Access-Control-Allow-Origin"))
	}
	if w.Header().Get("Access-Control-Allow-Credentials") == "true" {
		t.Fatal("通配符绝对不能与 Allow-Credentials 共存（可导致跨站带 Cookie 读写）")
	}
}
