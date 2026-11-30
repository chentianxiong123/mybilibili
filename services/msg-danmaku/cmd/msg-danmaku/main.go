package main

import (
	"context"
	"log"

	"mybilibili/pkg/auth"
	"mybilibili/pkg/common/logging"
	"mybilibili/pkg/observability"
)

func main() {
	// 统一日志: LOG_DIR 未设置则 stdout(dev 不落盘), 设置则写 <LOG_DIR>/msg-danmaku.log(部署落盘)。
	logWriter := logging.New(logging.Options{Name: "msg-danmaku"})
	defer logWriter.Close()

	// 可观测性基座：zap 结构化日志（复用文件轮转 writer）、OTEL 链路、Prometheus 指标。
	cleanupObs, err := observability.InitWithWriter(context.Background(), "msg-danmaku", logWriter.Writer())
	if err != nil {
		log.Printf("observability init degraded: %v", err)
	}
	defer cleanupObs()

	// 吊销名单 / 刷新令牌防重放：Redis 抖动时降级为进程内，不影响可用性
	auth.LogSetupWarning(auth.SetupStoresFromEnv())

	app, cleanup, err := NewApp(context.Background())
	if err != nil {
		log.Fatalf("init app: %v", err)
	}
	defer cleanup()

	if err := app.Run(); err != nil {
		log.Fatalf("http server: %v", err)
	}
}
