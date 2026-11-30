package observability

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"

	"mybilibili/pkg/config"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// RequestIDHeader 是请求 ID 的传递头。
const RequestIDHeader = "X-Request-ID"

// RequestID 生成/透传请求 ID 并写入响应头与 context。
func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.GetHeader(RequestIDHeader)
		if id == "" {
			id = newRequestID()
		}
		c.Set(RequestIDHeader, id)
		c.Writer.Header().Set(RequestIDHeader, id)
		ctx := WithRequestID(c.Request.Context(), id)
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}

func newRequestID() string {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "req-" + time.Now().Format("20060102150405.000000000")
	}
	return hex.EncodeToString(b[:])
}

// AccessLog 输出结构化访问日志，耗时与状态码可观测。
func AccessLog() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()

		l := FromContext(c.Request.Context())
		// logger 已带 request_id（WithRequestID 绑定），不再重复追加。
		l.Info("http access",
			zap.String("method", c.Request.Method),
			zap.String("path", c.Request.URL.Path),
			zap.Int("status", c.Writer.Status()),
			zap.Duration("cost", time.Since(start)),
			zap.String("ip", c.ClientIP()),
		)
		observe(c.Request.Method, c.Request.URL.Path, c.Writer.Status(), time.Since(start))
	}
}

// Recovery 捕获 panic 并写入结构化错误日志，避免进程崩溃。
func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				FromContext(c.Request.Context()).Error("panic recovered",
					zap.Any("error", err),
					zap.String("path", c.Request.URL.Path),
					zap.Stack("stack"),
				)
				c.AbortWithStatus(http.StatusInternalServerError)
			}
		}()
		c.Next()
	}
}

// CORSMiddleware 处理跨域：默认放行开发常用来源，生产由 ALLOWED_ORIGINS 精确指定。
//
// 与 traefik 的 CORS 不冲突：网关已处理时此中间件是幂等的，
// 未配置网关（dev / 直连容器）时由它兜底。
func CORSMiddleware() gin.HandlerFunc {
	allowed := parseAllowedOrigins(config.String("ALLOWED_ORIGINS", ""))
	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		permitted := origin != "" && originAllowed(origin, allowed)

		// 安全：通配符不能与 credentials 共存——否则任意站点可携带 Cookie 跨站读写。
		// 显式 "*" 只发通配头，不下发 Allow-Credentials。
		if permitted && originAllowedWildcard(allowed) {
			c.Header("Access-Control-Allow-Origin", "*")
			c.Header("Vary", "Origin")
		} else if permitted {
			c.Header("Access-Control-Allow-Origin", origin)
			c.Header("Vary", "Origin")
			c.Header("Access-Control-Allow-Credentials", "true")
			c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			c.Header("Access-Control-Allow-Headers", "Authorization, Content-Type, X-Request-ID")
			c.Header("Access-Control-Max-Age", "86400")
		}

		if c.Request.Method == http.MethodOptions {
			// 预检未命中白名单直接拒绝，不给任意来源放行。
			if !permitted {
				c.AbortWithStatus(http.StatusForbidden)
				return
			}
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

func originAllowedWildcard(allowed []string) bool {
	for _, a := range allowed {
		if a == "*" {
			return true
		}
	}
	return false
}

// parseAllowedOrigins 解析逗号分隔的允许来源；未配置时用开发默认。
func parseAllowedOrigins(v string) []string {
	if strings.TrimSpace(v) == "" {
		return []string{
			"http://localhost:3000", "http://127.0.0.1:3000",
			"http://localhost:8080", "http://127.0.0.1:8080",
		}
	}
	parts := strings.Split(v, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if s := strings.TrimSpace(p); s != "" {
			out = append(out, s)
		}
	}
	return out
}

func originAllowed(origin string, allowed []string) bool {
	for _, a := range allowed {
		if a == "*" || a == origin {
			return true
		}
	}
	return false
}
