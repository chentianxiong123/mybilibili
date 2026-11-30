package main

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"

	"mybilibili/live/internal/live"
	"mybilibili/pkg/auth"
	"mybilibili/pkg/config"
	"mybilibili/pkg/observability"
)

// App 聚合 live 服务依赖：db → repo/hub → service → handler。
type App struct {
	db       *sql.DB
	healthH  *observability.HealthHandler
	liveH    *live.HTTPHandler
	linkmicH *live.LinkmicHandler
	adminH   *live.AdminHandler
	httpAddr string
	jwt      *auth.JWT
}

// NewApp 一次装配全部依赖，返回 cleanup 释放资源。
func NewApp(ctx context.Context) (*App, func(), error) {
	db, err := sql.Open("postgres", config.String("PG_DSN", "[CONNECTION_STRING]"))
	if err != nil {
		return nil, nil, fmt.Errorf("open db: %w", err)
	}
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, nil, fmt.Errorf("ping db: %w", err)
	}

	liveRepo := live.NewRepository(db)
	liveHub := live.NewHub()
	liveSvc := live.NewService(liveRepo, liveHub)
	liveH := live.NewHTTPHandler(liveSvc, liveHub)

	linkmicRepo := live.NewLinkmicRepository(db)
	linkmicSvc := live.NewLinkmicService(linkmicRepo, liveHub, liveRepo)
	linkmicH := live.NewLinkmicHandler(linkmicSvc)

	adminH := live.NewAdminHandler(db)

	return &App{
		db: db,
		healthH: observability.NewHealthHandler(map[string]observability.HealthCheckFunc{
			"db": observability.SQLPing(db),
		}, 0),
		liveH:    liveH,
		linkmicH: linkmicH,
		adminH:   adminH,
		httpAddr: config.String("HTTP_ADDR", ":8087"),
		jwt:      auth.NewJWT(auth.RequireJWTSecret()),
	}, func() { _ = db.Close() }, nil
}

// Run 启动 HTTP 服务（阻塞）。
func (a *App) Run() error {
	mux := http.NewServeMux()
	mux.Handle("/metrics", observability.MetricsHandler())
	mux.Handle("/health", a.healthH)
	a.liveH.Register(mux)
	a.linkmicH.Register(mux)
	a.adminH.Register(mux)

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
		gin.WrapH(auth.IdentityMiddleware(a.jwt)(auth.AdminPathGuard(mux)))(c)
	})

	return observability.NewServer(a.httpAddr, engine).ListenAndServe()
}

// ginMode 返回 gin 运行模式：dev 用 debug，其余 release。
func ginMode() string {
	if strings.EqualFold(config.String("APP_ENV", ""), "dev") || strings.EqualFold(config.String("APP_ENV", ""), "development") {
		return gin.DebugMode
	}
	return gin.ReleaseMode
}
