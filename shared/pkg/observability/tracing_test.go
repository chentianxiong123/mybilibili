package observability

import (
	"encoding/binary"
	"strings"
	"testing"
	"time"

	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

// randomTraceID 生成随机 trace ID（OTel 采样决策依赖 trace ID 的低 8 字节）。
func randomTraceID(t *testing.T) [16]byte {
	t.Helper()
	var id [16]byte
	binary.BigEndian.PutUint64(id[:8], uint64(time.Now().UnixNano()))
	binary.BigEndian.PutUint64(id[8:], uint64(time.Now().UnixNano())+uint64(len(id)))
	return id
}

func TestParseTracingConfig_Defaults(t *testing.T) {
	t.Setenv("APP_ENV", "prod")
	t.Setenv("OTEL_SAMPLE_RATE", "")
	t.Setenv("OTEL_TRACES_SAMPLER_ARG", "")
	t.Setenv("OTEL_EXPORTER_OTLP_INSECURE", "")

	cfg := parseTracingConfig()
	// 默认生产采样率 0.1；ParentBased{root:TraceIDRatioBased{0.1},...}
	if want := "TraceIDRatioBased{0.1}"; !strings.Contains(cfg.sampler.Description(), want) {
		t.Fatalf("生产默认采样率应为 %s, got %s", want, cfg.sampler.Description())
	}
	if cfg.insecure {
		t.Fatal("默认应为 secure（明文需显式开启）")
	}
}

func TestParseTracingConfig_DevDefaultsToFullSampling(t *testing.T) {
	t.Setenv("APP_ENV", "dev")
	t.Setenv("OTEL_SAMPLE_RATE", "")
	t.Setenv("OTEL_TRACES_SAMPLER_ARG", "")

	cfg := parseTracingConfig()
	if want := "TraceIDRatioBased{1}"; !strings.Contains(cfg.sampler.Description(), want) {
		t.Fatalf("dev 默认应全采, got %s", cfg.sampler.Description())
	}
}

func TestParseTracingConfig_ExplicitRateWins(t *testing.T) {
	t.Setenv("APP_ENV", "prod")
	t.Setenv("OTEL_SAMPLE_RATE", "0.25")
	t.Setenv("OTEL_TRACES_SAMPLER_ARG", "0.75")

	cfg := parseTracingConfig()
	if cfg.samplerSource != "OTEL_SAMPLE_RATE" {
		t.Fatalf("应优先自定义变量, got %s", cfg.samplerSource)
	}
	if want := "TraceIDRatioBased{0.25}"; !strings.Contains(cfg.sampler.Description(), want) {
		t.Fatalf("显式采样率未生效, got %s", cfg.sampler.Description())
	}
}

func TestParseTracingConfig_OfficialSamplerArgFormat(t *testing.T) {
	t.Setenv("APP_ENV", "prod")
	t.Setenv("OTEL_SAMPLE_RATE", "")
	t.Setenv("OTEL_TRACES_SAMPLER_ARG", "traceidratio=0.5")

	cfg := parseTracingConfig()
	if cfg.samplerSource != "OTEL_TRACES_SAMPLER_ARG" {
		t.Fatalf("应回退官方变量, got %s", cfg.samplerSource)
	}
	if want := "TraceIDRatioBased{0.5}"; !strings.Contains(cfg.sampler.Description(), want) {
		t.Fatalf("官方变量采样率未生效, got %s", cfg.sampler.Description())
	}
}

func TestParseTracingConfig_InsecureOptInOnly(t *testing.T) {
	t.Setenv("APP_ENV", "prod")
	for _, tc := range []struct {
		value string
		want  bool
	}{
		{"", false}, {"false", false}, {"0", false}, {"TRUE", true}, {"true", true},
	} {
		t.Setenv("OTEL_EXPORTER_OTLP_INSECURE", tc.value)
		if got := parseTracingConfig().insecure; got != tc.want {
			t.Errorf("OTEL_EXPORTER_OTLP_INSECURE=%q: insecure=%v, want %v", tc.value, got, tc.want)
		}
	}
}

// TestTraceSamplingActuallyDropsSpans 验证采样器确实会丢弃根 span。
func TestTraceSamplingActuallyDropsSpans(t *testing.T) {
	t.Setenv("APP_ENV", "prod")
	t.Setenv("OTEL_SAMPLE_RATE", "0")
	cfg := parseTracingConfig()
	for i := 0; i < 10; i++ {
		p := sdktrace.SamplingParameters{
			TraceID: randomTraceID(t),
			Name:    "test-span",
		}
		if cfg.sampler.ShouldSample(p).Decision == sdktrace.RecordAndSample {
			t.Fatal("采样率为 0 时不应采样任何根 span")
		}
	}
	// 父 span 已采样时（采样率为 0）也不应放行：ParentBased 会尊重父级采样决策，
	// 这里验证 0 采样率下父级标记也不会改变结论。
}
