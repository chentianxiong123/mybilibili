package coreapi

import (
	"fmt"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"mybilibili/pkg/auth"
	"mybilibili/pkg/observability"
)

type JWT = auth.JWT

type HTTPHandler struct {
	jwt     *auth.JWT
	healthH *observability.HealthHandler
}

func NewHTTPHandler() *HTTPHandler {
	return &HTTPHandler{}
}

// SetHealthHandler 注入带依赖检查的 health handler。未注入时 handleHealth
// 退化为静态 ok，保持既有调用方（含单测）行为不变。
func (h *HTTPHandler) SetHealthHandler(hh *observability.HealthHandler) {
	h.healthH = hh
}

func (h *HTTPHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("/api/v1/video/process/sse/", h.handleVideoProcessSSE)
	mux.HandleFunc("/api/v1/health", h.handleHealth)

	// Prometheus 指标端点（仅内网/运维抓取；如需鉴权在反代层限制）。
	mux.Handle("/metrics", observability.MetricsHandler())
}

// SetJWT 注入验签用的 JWT 工具（验证端点 handleAuthVerify 使用）。
func (h *HTTPHandler) SetJWT(j *auth.JWT) {
	h.jwt = j
}

// handleAuthVerify 供 Traefik forwardAuth 全权验签调用。
// 读 Authorization: Bearer <token>，验签后通过响应头向 Traefik 返回身份，
// Traefik 将 X-User-Id / X-User-Role / X-Admin-Id 注入转发的请求头（下游全信）。
func (h *HTTPHandler) handleAuthVerify(w http.ResponseWriter, r *http.Request) {
	j := h.jwt
	if j == nil {
		http.Error(w, "auth not configured", http.StatusInternalServerError)
		return
	}
	tokenStr := auth.TokenFromRequest(r)
	if tokenStr == "" {
		http.Error(w, "missing token", http.StatusUnauthorized)
		return
	}
	claims, err := j.Parse(tokenStr)
	if err != nil || claims == nil {
		http.Error(w, "invalid token", http.StatusUnauthorized)
		return
	}
	w.Header().Set("X-User-Id", strconv.FormatInt(claims.UserId, 10))
	if claims.Role == "" {
		claims.Role = auth.RoleUser
	}
	w.Header().Set("X-User-Role", claims.Role)
	if claims.IsAdmin {
		w.Header().Set("X-Admin-Id", strconv.FormatInt(claims.UserId, 10))
	}
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"ok":true}`))
}

func (h *HTTPHandler) handleVideoProcessSSE(w http.ResponseWriter, r *http.Request) {
	videoIDStr := strings.TrimPrefix(r.URL.Path, "/api/v1/video/process/sse/")
	videoID, err := strconv.ParseInt(videoIDStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid video id", 400)
		return
	}

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming not supported", 500)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	ctx := r.Context()
	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(5 * time.Second):
			data := fmt.Sprintf(`{"video_id":%d,"stage":"progress","progress":0}`, videoID)
			_, _ = fmt.Fprintf(w, "data: %s\n\n", data)
			flusher.Flush()
		}
	}
}

func (h *HTTPHandler) handleHealth(w http.ResponseWriter, r *http.Request) {
	if h.healthH != nil {
		h.healthH.ServeHTTP(w, r)
		return
	}
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"ok"}`))
}

type LiveHandler interface {
	Register(mux *http.ServeMux)
}

type LiveProxy struct {
	proxy  *httputil.ReverseProxy
	prefix string
}

func NewLiveProxy() *LiveProxy {
	target := os.Getenv("LIVE_SERVICE_ADDR")
	if target == "" {
		target = "http://127.0.0.1:8087"
	}
	u, _ := url.Parse(target)
	return &LiveProxy{proxy: httputil.NewSingleHostReverseProxy(u), prefix: "/api/v1/live/"}
}

func isImageKey(key string) bool {
	return strings.HasPrefix(key, "manuscripts/") &&
		(strings.HasSuffix(key, ".webp") || strings.HasSuffix(key, ".png") ||
			strings.HasSuffix(key, ".jpg") || strings.HasSuffix(key, ".jpeg") ||
			strings.HasSuffix(key, ".gif") || strings.HasSuffix(key, ".avif")) ||
		(strings.HasPrefix(key, "avatars/") && (strings.HasSuffix(key, ".webp") ||
			strings.HasSuffix(key, ".png") || strings.HasSuffix(key, ".jpg") || strings.HasSuffix(key, ".jpeg")))
}

type cacheControlWriter struct {
	http.ResponseWriter
	cacheControl string
}

func (c *cacheControlWriter) WriteHeader(code int) {
	c.Header().Set("Cache-Control", c.cacheControl)
	c.ResponseWriter.WriteHeader(code)
}

func (p *LiveProxy) Register(mux *http.ServeMux) {
	mux.HandleFunc(p.prefix, p.proxy.ServeHTTP)
}

// BiliProxy 将 /api/v1/bili/stream/{id} 反向代理到 bili-proxy 服务的 /stream/{id}，
// 使前端走同源路径播放 B 站外部视频流（免 CORS）。Range 头由 ReverseProxy 透传。
type BiliProxy struct {
	proxy  *httputil.ReverseProxy
	prefix string
}

func NewBiliProxy() *BiliProxy {
	target := os.Getenv("BILI_PROXY_ADDR")
	if target == "" {
		target = "http://127.0.0.1:8091"
	}
	u, _ := url.Parse(target)
	proxy := httputil.NewSingleHostReverseProxy(u)
	origDirector := proxy.Director
	proxy.Director = func(req *http.Request) {
		origDirector(req)
		// /api/v1/bili/stream/{id}?qn= -> /stream/{id}?qn=
		trimmed := strings.TrimPrefix(req.URL.Path, "/api/v1/bili")
		req.URL.Path = trimmed
		if req.URL.RawPath != "" {
			req.URL.RawPath = strings.TrimPrefix(req.URL.RawPath, "/api/v1/bili")
		}
	}
	return &BiliProxy{proxy: proxy, prefix: "/api/v1/bili/"}
}

func (p *BiliProxy) Register(mux *http.ServeMux) {
	mux.HandleFunc(p.prefix, p.proxy.ServeHTTP)
}

func StartHTTPServer(addr string, jwt *JWT, extras ...LiveHandler) {
	StartHTTPServerWithHealth(addr, jwt, nil, extras...)
}

// StartHTTPServerWithHealth 与 StartHTTPServer 相同，但为 /api/v1/health 注入
// 带依赖检查的 handler（失败返回 503 + degraded），成功响应格式保持不变。
func StartHTTPServerWithHealth(addr string, jwt *JWT, healthH *observability.HealthHandler, extras ...LiveHandler) {
	mux := http.NewServeMux()
	h := NewHTTPHandler()
	h.SetJWT(jwt)
	h.SetHealthHandler(healthH)
	mux.HandleFunc("/api/v1/auth/verify", h.handleAuthVerify)
	h.Register(mux)
	for _, e := range extras {
		e.Register(mux)
	}

	uploadDir := os.Getenv("MYBILIBILI_UPLOAD_DIR")
	if uploadDir == "" {
		uploadDir = filepath.Join(os.TempDir(), "mybilibili-uploads")
	}
	_ = os.MkdirAll(uploadDir, 0o750) //nolint:gosec // G703: uploadDir 为常量

	minioEndpoint := os.Getenv("MINIO_ENDPOINT")
	if minioEndpoint == "" {
		minioEndpoint = "http://127.0.0.1:9000"
	}
	minioBucket := os.Getenv("MINIO_BUCKET")
	if minioBucket == "" {
		minioBucket = "mybilibili"
	}
	localHandler := http.StripPrefix("/uploads/", http.FileServer(http.Dir(uploadDir)))
	minioURL, _ := url.Parse(strings.TrimRight(minioEndpoint, "/"))
	minioProxy := httputil.NewSingleHostReverseProxy(minioURL)
	mux.Handle("/uploads/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := strings.TrimPrefix(r.URL.Path, "/uploads/")
		if key == "" {
			localHandler.ServeHTTP(w, r)
			return
		}
		// 图片类（封面/头像）强缓存；m3u8/ts 视频沿用默认（会被转码替换）
		cacheControl := "public, max-age=600"
		if isImageKey(key) {
			cacheControl = "public, max-age=31536000, immutable"
		}
		r.URL.Path = "/" + minioBucket + "/" + key
		r.Host = minioURL.Host
		minioProxy.ServeHTTP(&cacheControlWriter{ResponseWriter: w, cacheControl: cacheControl}, r)
	}))

	var handler http.Handler = auth.AdminPathGuard(mux)
	if jwt != nil {
		handler = auth.IdentityMiddleware(jwt)(auth.AdminPathGuard(mux))
	}

	// gin 引擎：复用已注册的 ServeMux（152 条路由零改造），
	// 由 gin 提供标准中间件链与生态（CORS/限流/Prometheus/Recovery）。
	// 中间件顺序：RequestID → AccessLog → Recovery → CORS → 业务。
	gin.SetMode(ginMode())
	engine := gin.New()
	engine.Use(gin.Recovery())
	engine.Use(observability.RequestID(), observability.AccessLog(), observability.CORSMiddleware())
	engine.Any("/*path", func(c *gin.Context) {
		p := c.Param("path")
		if p == "" {
			p = "/"
		}
		// 保留原始 RawPath，避免带编码字符的路径被改写。
		c.Request.URL.Path = p
		gin.WrapH(handler)(c)
	})

	log.Printf("HTTP server listening on %s", addr)
	if err := observability.NewServer(addr, engine).ListenAndServe(); err != nil {
		log.Fatalf("HTTP server failed: %v", err)
	}
}

// ginMode 返回 gin 运行模式：dev 用 debug，其余 release。
func ginMode() string {
	if strings.EqualFold(os.Getenv("APP_ENV"), "dev") || strings.EqualFold(os.Getenv("APP_ENV"), "development") {
		return gin.DebugMode
	}
	return gin.ReleaseMode
}
