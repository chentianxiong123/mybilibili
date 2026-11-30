package observability

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.26.0"
	"go.opentelemetry.io/otel/trace"
)

// tracer 是包级 tracer，服务名在 Init 时确定。
var tracer trace.Tracer

// tracingConfig 是从环境解析出来的 tracing 配置（便于单测）。
type tracingConfig struct {
	endpoint      string
	insecure      bool
	sampler       sdktrace.Sampler
	samplerSource string
}

// parseTracingConfig 解析采样与导出安全配置：
//   - 采样率：优先 OTEL_SAMPLE_RATE（0..1），其次 OTEL_TRACES_SAMPLER_ARG
//     （兼容官方 env 名，仅解析 "traceidratio" / 纯数字），默认 dev=1.0，其他=0.1；
//   - endpoint：兼容 http(s)://host:port 写法（生产 env 用的是完整 URL），
//     剥掉 scheme/path 传给只接受 host:port 的 WithEndpoint；
//   - 明文传输：默认 secure；显式 OTEL_EXPORTER_OTLP_INSECURE=true（大小写不敏感）
//     或 http:// scheme（未被显式 false 覆盖）才使用 insecure 明文通道，避免生产 trace 数据裸奔。
func parseTracingConfig() tracingConfig {
	endpoint, schemeInsecure := endpointFromEnv()
	cfg := tracingConfig{
		endpoint: endpoint,
		insecure: explicitInsecure(schemeInsecure),
	}

	rate := 0.1
	if isDev() {
		rate = 1.0
	}
	if v, src, ok := firstSamplerArg(); ok {
		rate, cfg.samplerSource = v, src
	}

	cfg.sampler = sdktrace.ParentBased(sdktrace.TraceIDRatioBased(clampRate(rate)))
	return cfg
}

// endpointFromEnv 取 OTLP endpoint 并归一成 WithEndpoint 需要的 host:port。
// 官方 TRACES_ENDPOINT 优先于通用变量；http:// scheme 同时隐含明文传输。
func endpointFromEnv() (string, bool) {
	raw := strings.TrimSpace(os.Getenv("OTEL_EXPORTER_OTLP_TRACES_ENDPOINT"))
	if raw == "" {
		raw = strings.TrimSpace(os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT"))
	}
	lower := strings.ToLower(raw)
	switch {
	case strings.HasPrefix(lower, "http://"):
		return trimEndpointPath(raw[len("http://"):]), true
	case strings.HasPrefix(lower, "https://"):
		return trimEndpointPath(raw[len("https://"):]), false
	default:
		return trimEndpointPath(raw), false
	}
}

// trimEndpointPath 去掉 URL 可能携带的 /v1/traces 路径或查询串。
func trimEndpointPath(s string) string {
	if i := strings.IndexAny(s, "/?"); i >= 0 {
		return s[:i]
	}
	return s
}

// explicitInsecure：显式 INSECURE 环境变量（TRACES_* 优先）压过 scheme 推断；
// 都没设置时才按 http:// scheme 推断为明文，保持默认 secure-first。
func explicitInsecure(schemeInsecure bool) bool {
	for _, key := range []string{"OTEL_EXPORTER_OTLP_TRACES_INSECURE", "OTEL_EXPORTER_OTLP_INSECURE"} {
		if v := strings.TrimSpace(os.Getenv(key)); v != "" {
			return strings.EqualFold(v, "true")
		}
	}
	return schemeInsecure
}

// first samplerArg 依次读取自定义与官方采样率变量，返回首个有效值。
func firstSamplerArg() (float64, string, bool) {
	for _, key := range []string{"OTEL_SAMPLE_RATE", "OTEL_TRACES_SAMPLER_ARG"} {
		v := strings.TrimSpace(os.Getenv(key))
		if v == "" {
			continue
		}
		// 官方变量可能是 "traceidratio=0.5"，兼容纯数字与 key=value 形式。
		if i := strings.IndexByte(v, '='); i >= 0 {
			if !strings.EqualFold(strings.TrimSpace(v[:i]), "traceidratio") {
				continue
			}
			v = strings.TrimSpace(v[i+1:])
		}
		if f, err := strconv.ParseFloat(v, 64); err == nil && f >= 0 && f <= 1 {
			return f, key, true
		}
	}
	return 0, "", false
}

func clampRate(rate float64) float64 {
	if rate < 0 {
		return 0
	}
	if rate > 1 {
		return 1
	}
	return rate
}

// initTracing 配置 OTLP trace 导出与采样。
// 未设置 OTEL_EXPORTER_OTLP_ENDPOINT 时返回 nil（不阻断启动，仅无 trace）。
func initTracing(ctx context.Context, service string) func() {
	tracer = otel.Tracer(service)

	cfg := parseTracingConfig()
	if cfg.endpoint == "" {
		return nil
	}

	opts := []otlptracegrpc.Option{otlptracegrpc.WithEndpoint(cfg.endpoint)}
	if cfg.insecure {
		opts = append(opts, otlptracegrpc.WithInsecure())
	}
	exp, err := otlptracegrpc.New(ctx, opts...)
	if err != nil {
		// 导出器不可用不影响服务可用性。
		return nil
	}

	res, err := resource.Merge(resource.Default(), resource.NewWithAttributes(
		semconv.SchemaURL,
		semconv.ServiceNameKey.String(service),
		semconv.DeploymentEnvironmentKey.String(envOr("APP_ENV", "dev")),
	))
	if err != nil {
		res = resource.Default()
	}

	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exp),
		sdktrace.WithResource(res),
		sdktrace.WithSampler(cfg.sampler),
	)
	otel.SetTracerProvider(tp)
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{}, propagation.Baggage{},
	))

	return func() {
		if err := tp.Shutdown(ctx); err != nil {
			fmt.Fprintf(os.Stderr, "observability: shutdown tracer: %v\n", err)
		}
	}
}

func envOr(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return def
}

// Span 启动一个子 span，返回 ctx 与结束函数。
func Span(ctx context.Context, name string, attrs ...attribute.KeyValue) (context.Context, func()) {
	if tracer == nil {
		return ctx, func() {}
	}
	ctx, span := tracer.Start(ctx, name, trace.WithAttributes(attrs...))
	return ctx, func() { span.End() }
}
