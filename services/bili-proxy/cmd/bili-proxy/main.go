package main

import (
	"context"
	"log"

	"mybilibili/pkg/observability"
)

func main() {
	// 可观测性基座：zap 日志（stderr）、OTEL 链路、Prometheus 指标。
	cleanupObs, err := observability.Init(context.Background(), "bili-proxy")
	if err != nil {
		log.Printf("observability init degraded: %v", err)
	}
	defer cleanupObs()

	app, cleanup, err := NewApp(context.Background())
	if err != nil {
		log.Fatalf("init app: %v", err)
	}
	defer cleanup()

	if err := app.Run(); err != nil {
		log.Fatalf("http server: %v", err)
	}
}
