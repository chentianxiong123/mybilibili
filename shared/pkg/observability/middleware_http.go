package observability

import (
	"net/http"
	"strings"
	"time"

	"go.uber.org/zap"
)

// 本文件提供 net/http 形态的中间件。
//
// 项目现状是 286 处 http.NewServeMux + mux.HandleFunc（net/http），
// gin 版中间件（middleware.go）无法直接挂载。这里给出等价的
// func(http.Handler) http.Handler 形态，供存量服务零改造接入；
// 将来迁 gin 时可切回 middleware.go 的 gin.HandlerFunc。

// statusRecorder 记录响应状态码，供访问日志与指标使用。
type statusRecorder struct {
	http.ResponseWriter
	status int
	bytes  int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func (r *statusRecorder) Write(b []byte) (int, error) {
	if r.status == 0 {
		r.status = http.StatusOK
	}
	n, err := r.ResponseWriter.Write(b)
	r.bytes += n
	return n, err
}

// Flush 透传，避免 SSE / 流式响应被缓冲破坏。
func (r *statusRecorder) Flush() {
	if f, ok := r.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

// Unwrap 向 http.ResponseController（Go 1.20+）暴露底层 ResponseWriter，
// 使 Flush / Hijack / Push / EnableFullDuplex 等能力探测可穿透本包装器。
// 这样 WebSocket upgrade（依赖 http.Hijacker）与 HTTP/2 Server Push 不会因
// 中间件包装而失效，无需逐一转发所有可选接口。
func (r *statusRecorder) Unwrap() http.ResponseWriter { return r.ResponseWriter }

// RequestIDHTTP 生成/透传请求 ID，写入响应头与 context。
func RequestIDHTTP(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := requestIDOrNew(r.Header.Get(RequestIDHeader))
		w.Header().Set(RequestIDHeader, id)
		next.ServeHTTP(w, r.WithContext(WithRequestID(r.Context(), id)))
	})
}

// AccessLogHTTP 输出结构化访问日志并记录 Prometheus 指标。
func AccessLogHTTP(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)

		cost := time.Since(start)
		// logger 已带 request_id（WithRequestID 绑定），此处不再重复追加。
		FromContext(r.Context()).Info("http access",
			zap.String("method", r.Method),
			zap.String("path", r.URL.Path),
			zap.Int("status", rec.status),
			zap.Int("bytes", rec.bytes),
			zap.Duration("cost", cost),
			zap.String("ip", clientIP(r)),
		)
		observe(r.Method, normalizePath(r.URL.Path), rec.status, cost)
	})
}

// RecoveryHTTP 捕获 panic，记结构化错误日志并返回 500，避免进程崩溃。
//
//nolint:contextcheck // panic 兜底中间件,ctx 由下游持有
func RecoveryHTTP(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				FromContext(r.Context()).Error("panic recovered",
					zap.Any("error", err),
					zap.String("path", r.URL.Path),
					zap.String("method", r.Method),
					zap.Stack("stack"),
				)
				w.WriteHeader(http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// Chain 按顺序包裹 handler：Chain(h, A, B) = A(B(h))。
func Chain(h http.Handler, mws ...func(http.Handler) http.Handler) http.Handler {
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}
	return h
}

// clientIP 取客户端 IP，优先 X-Forwarded-For 首段。
func clientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		for i := 0; i < len(xff); i++ {
			if xff[i] == ',' {
				return strings.TrimSpace(xff[:i])
			}
		}
		return strings.TrimSpace(xff)
	}
	if xr := r.Header.Get("X-Real-IP"); xr != "" {
		return strings.TrimSpace(xr)
	}
	return r.RemoteAddr
}
