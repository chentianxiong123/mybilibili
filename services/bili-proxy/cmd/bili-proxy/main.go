package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"os"
	"strings"

	_ "github.com/lib/pq"
	"mybilibili/bili-proxy/internal/bilibili"
	"mybilibili/bili-proxy/internal/proxy"
	"github.com/gin-gonic/gin"
	"mybilibili/pkg/observability"
)

const defaultListen = ":8091"

func main() {
	// 可观测性基座：zap 日志（stderr）、OTEL 链路、Prometheus 指标。
	cleanupObs, err := observability.Init(context.Background(), "bili-proxy")
	if err != nil {
		log.Printf("observability init degraded: %v", err)
	}
	defer cleanupObs()

	listen := os.Getenv("LISTEN")
	if listen == "" {
		listen = defaultListen
	}
	pgDSN := os.Getenv("PG_DSN")
	if pgDSN == "" {
		pgDSN = "postgres://postgres:postgres@localhost:5432/mybilibili?sslmode=disable"
	}
	db, err := sql.Open("postgres", pgDSN)
	if err != nil {
		log.Fatalf("open db: %v", err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		log.Fatalf("ping db: %v", err)
	}

	client := bilibili.NewClient(os.Getenv("BILI_SESSDATA"))

	mux := http.NewServeMux()
	proxy.NewHandler(db, client).Register(mux)

	// 可观测性中间件链：RequestID → 访问日志/指标 → panic 兜底。
	handler := observability.Chain(mux,
		observability.RequestIDHTTP,
		observability.AccessLogHTTP,
		observability.RecoveryHTTP,
	)

	// gin 引擎：复用已注册的 ServeMux（路由零改造），由 gin 提供标准中间件链。
	gin.SetMode(ginMode())
	engine := gin.New()
	engine.Use(gin.Recovery())
	engine.Use(observability.RequestID(), observability.AccessLog(), observability.CORSMiddleware())
	engine.Any("/*path", func(c *gin.Context) {
		p := c.Param("path")
		if p == "" {
			p = "/"
		}
		c.Request.URL.Path = p
		gin.WrapH(handler)(c)
	})

	log.Printf("bili-proxy listening on %s", listen)
	if err := observability.NewServer(listen, engine).ListenAndServe(); err != nil {
		log.Fatalf("http server: %v", err)
	}
}

// ginMode 返回 gin 运行模式：dev 用 debug，其余 release。
func ginMode() string {
	if strings.EqualFold(os.Getenv("APP_ENV"), "dev") || strings.EqualFold(os.Getenv("APP_ENV"), "development") {
		return gin.DebugMode
	}
	return gin.ReleaseMode
}