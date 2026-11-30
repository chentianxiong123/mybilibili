// Package observability 提供统一的可观测性基座：结构化日志（zap）、
// 链路追踪（OpenTelemetry）、指标（Prometheus）、请求 ID 与 HTTP 中间件链。
//
// 设计原则：
//   - 初始化失败不 panic，降级到标准库 slog，保证服务可启动；
//   - 全部中间件对 *gin.Context 与 http.Handler 双形态可用；
//   - 日志自动携带 trace_id / span_id，实现日志与调用链关联。
package observability

import (
	"context"
	"io"
	"log/slog"
	"os"
	"strings"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// ctxKey 是包内私有 context key 类型，避免跨包冲突。
type ctxKey string

const (
	ctxKeyRequestID ctxKey = "request_id"
	ctxKeyLogger    ctxKey = "logger"
)

// Init 初始化可观测性基座。service 形如 "core"、"search"。
// 返回的 cleanup 在进程退出时调用，刷新缓冲并关闭 trace 导出。
//
// 日志输出默认 stderr；若调用方已有文件轮转（common/logging），
// 用 InitWithWriter 注入其 io.Writer，避免双日志体系与部署丢日志。
func Init(ctx context.Context, service string) (func(), error) {
	return InitWithWriter(ctx, service, nil)
}

// InitWithWriter 与 Init 相同，但把 zap 输出重定向到 w（w 为 nil 时用 stderr）。
func InitWithWriter(ctx context.Context, service string, w io.Writer) (func(), error) {
	cleanups := make([]func(), 0, 2)

	logger := newLogger(service, w)
	zap.ReplaceGlobals(logger)
	slog.SetDefault(slog.New(newSlogHandler(logger)))
	cleanups = append(cleanups, func() { _ = logger.Sync() })

	shutdownTrace := initTracing(ctx, service)
	if shutdownTrace != nil {
		cleanups = append(cleanups, shutdownTrace)
	}

	return func() {
		for i := len(cleanups) - 1; i >= 0; i-- {
			cleanups[i]()
		}
	}, nil
}

// newLogger 构造 zap logger：生产 JSON、开发彩色控制台。
// w 为 nil 时输出 stderr；非 nil 时写调用方提供的 writer（如文件轮转）。
func newLogger(service string, w io.Writer) *zap.Logger {
	encCfg := zap.NewProductionEncoderConfig()
	encCfg.TimeKey = "ts"
	encCfg.EncodeTime = zapcore.ISO8601TimeEncoder
	encCfg.EncodeLevel = zapcore.LowercaseLevelEncoder

	level := zapcore.InfoLevel
	if strings.EqualFold(os.Getenv("LOG_LEVEL"), "debug") || isDev() {
		level = zapcore.DebugLevel
	}

	// 用 zapcore 直连 writer，避免 zap.Config 只能按路径输出的限制。
	sink := w
	if sink == nil {
		sink = os.Stderr
	}
	ws := zapcore.AddSync(sink)
	enc := zapcore.NewConsoleEncoder(encCfg)
	if !isDev() {
		enc = zapcore.NewJSONEncoder(encCfg)
	}
	core := zapcore.NewCore(enc, ws, level)
	l := zap.New(core, zap.AddCaller(), zap.AddStacktrace(zapcore.ErrorLevel))
	return l.With(zap.String("service", service))
}

func isDev() bool {
	v := strings.ToLower(os.Getenv("APP_ENV"))
	return v == "dev" || v == "development" || v == "local"
}

// FromContext 取出请求级 logger；无则回落到全局 L()。
func FromContext(ctx context.Context) *zap.Logger {
	if ctx != nil {
		if l, ok := ctx.Value(ctxKeyLogger).(*zap.Logger); ok && l != nil {
			return l
		}
	}
	return L()
}

// L 返回全局 logger。
func L() *zap.Logger { return zap.L() }

// WithRequestID 把请求 ID 绑定到 logger 与 context。
func WithRequestID(ctx context.Context, id string) context.Context {
	ctx = context.WithValue(ctx, ctxKeyRequestID, id)
	return context.WithValue(ctx, ctxKeyLogger, L().With(zap.String("request_id", id)))
}

// RequestIDFrom 取当前请求 ID，缺失返回空串。
func RequestIDFrom(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	if v, ok := ctx.Value(ctxKeyRequestID).(string); ok {
		return v
	}
	return ""
}