package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"

	"mybilibili/bili-proxy/internal/bilibili"
	"mybilibili/bili-proxy/internal/proxy"
	"mybilibili/pkg/config"
	"mybilibili/pkg/observability"
)

const defaultListen = ":8091"

// App 聚合 bili-proxy 服务依赖：db → client → handler。
type App struct {
	db      *sql.DB
	healthH *observability.HealthHandler
	proxyH  *proxy.Handler
	listen  string
}

// NewApp 一次装配全部依赖，返回 cleanup 释放 db 资源。
func NewApp(ctx context.Context) (*App, func(), error) {
	listen := config.String("LISTEN", defaultListen)
	pgDSN := config.String("PG_DSN", "postgres://postgres:postgres@localhost:5432/mybilibili?sslmode=disable")
	db, err := sql.Open("postgres", pgDSN)
	if err != nil {
		return nil, nil, fmt.Errorf("open db: %w", err)
	}
	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, nil, fmt.Errorf("ping db: %w", err)
	}

	client := bilibili.NewClient(config.String("BILI_SESSDATA", ""))
	proxyH := proxy.NewHandler(db, client)

	return &App{
		db: db,
		healthH: observability.NewHealthHandler(map[string]observability.HealthCheckFunc{
			"db": observability.SQLPing(db),
		}, 0),
		proxyH: proxyH,
		listen: listen,
	}, func() { _ = db.Close() }, nil
}

// Run 启动 HTTP 服务（阻塞）。
func (a *App) Run() error {
	mux := http.NewServeMux()
	a.proxyH.Register(mux)

	// /api/v1/bili/health 由 proxyH 静态注册；在 cmd 层拦截该路径，
	// 改为带 DB 依赖检查的 health handler（不修改 internal/proxy）。
	root := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/bili/health" {
			a.healthH.ServeHTTP(w, r)
			return
		}
		mux.ServeHTTP(w, r)
	})

	// 可观测性中间件链：RequestID → 访问日志/指标 → panic 兜底。
	handler := observability.Chain(root,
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

	log.Printf("bili-proxy listening on %s", a.listen)
	return observability.NewServer(a.listen, engine).ListenAndServe()
}

// ginMode 返回 gin 运行模式：dev 用 debug，其余 release。
func ginMode() string {
	if strings.EqualFold(config.String("APP_ENV", ""), "dev") || strings.EqualFold(config.String("APP_ENV", ""), "development") {
		return gin.DebugMode
	}
	return gin.ReleaseMode
}
