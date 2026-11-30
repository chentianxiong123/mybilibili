package observability

import (
	"bufio"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestValidRequestID(t *testing.T) {
	good := []string{
		"abc123", "req-0123456789", "a.b_c-d", strings.Repeat("x", 128),
	}
	for _, id := range good {
		if !validRequestID(id) {
			t.Errorf("合法 ID 被拒: %q", id)
		}
	}
	bad := []string{
		"", strings.Repeat("x", 129), "hello world", "bad\ninjected",
		"bad\r\nX-Evil: 1", "a/b", "a:b", "<script>", "中文", "\x00",
	}
	for _, id := range bad {
		if validRequestID(id) {
			t.Errorf("非法 ID 被放行: %q", id)
		}
		if got := requestIDOrNew(id); got == id || !validRequestID(got) {
			t.Errorf("非法 ID 应生成新 ID, got %q", got)
		}
	}
}

func TestRequestID_GinRejectsMalformedHeader(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(RequestID())
	r.GET("/ping", func(c *gin.Context) {
		c.String(200, RequestIDFrom(c.Request.Context()))
	})

	for _, bad := range []string{"line\nbreak", strings.Repeat("x", 200), "a b"} {
		req := httptest.NewRequest(http.MethodGet, "/ping", nil)
		req.Header.Set(RequestIDHeader, bad)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		got := w.Body.String()
		if got == bad || !validRequestID(got) {
			t.Errorf("gin 应拒绝非法头 %q, got %q", bad, got)
		}
		if w.Header().Get(RequestIDHeader) != got {
			t.Fatalf("响应头应回写净化后的 ID: %q", got)
		}
	}
}

func TestRequestIDHTTP_PreservesValidHeader(t *testing.T) {
	h := RequestIDHTTP(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(RequestIDFrom(r.Context())))
	}))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set(RequestIDHeader, "valid-id_123")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Body.String() != "valid-id_123" {
		t.Fatalf("合法 ID 应透传, got %q", w.Body.String())
	}
}

// fakeHijacker 实现 http.Hijacker，验证 statusRecorder 经 Unwrap 后仍可升级连接。
type fakeHijacker struct {
	*httptest.ResponseRecorder
	hijacked bool
}

func (f *fakeHijacker) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	f.hijacked = true
	client, server := net.Pipe()
	_ = client.Close()
	return server, bufio.NewReadWriter(bufio.NewReader(server), bufio.NewWriter(server)), nil
}

func TestStatusRecorderUnwrapKeepsHijack(t *testing.T) {
	base := &fakeHijacker{ResponseRecorder: httptest.NewRecorder()}
	rec := &statusRecorder{ResponseWriter: base}

	if _, ok := rec.Unwrap().(http.Hijacker); !ok {
		t.Fatal("Unwrap 应暴露底层 Hijacker")
	}

	// http.ResponseController（Go 1.20+）通过 Unwrap 链找到 Hijacker。
	ctrl := http.NewResponseController(rec)
	_, _, err := ctrl.Hijack()
	if err != nil {
		t.Fatalf("ResponseController.Hijack 失败（WebSocket upgrade 会失效）: %v", err)
	}
	if !base.hijacked {
		t.Fatal("底层 Hijacker 未被调用")
	}
}
