package main

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"

	"mybilibili/pkg/auth"
	"mybilibili/pkg/config"
	"mybilibili/pkg/observability"
	"mybilibili/studio/internal/studio"
)

// App 聚合 studio 服务的全部依赖，替代 main 里散落的构造代码。
// 所有依赖在 NewApp 中一次装配，Run 只负责启动 HTTP 服务。
type App struct {
	db        *sql.DB
	healthH   *observability.HealthHandler
	handler   *studio.Handler
	httpAddr  string
	assetsDir string
	jwt       *auth.JWT
}

// NewApp 构造应用并装配依赖。返回的 cleanup 在退出时释放资源。
func NewApp(ctx context.Context) (*App, func(), error) {
	dsn := config.String("PG_DSN", "[CONNECTION_STRING]")
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, nil, fmt.Errorf("open db: %w", err)
	}
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, nil, fmt.Errorf("ping db: %w", err)
	}

	// 依赖链：repo → service → handler
	repo := studio.NewRepository(db)
	svc := studio.NewService(repo)
	h := studio.NewHandler(svc)

	dataDir := config.String("STUDIO_DATA_DIR", "/tmp/studio-data")
	assetsDir := filepath.Join(dataDir, "assets")

	return &App{
		db: db,
		healthH: observability.NewHealthHandler(map[string]observability.HealthCheckFunc{
			"db": observability.SQLPing(db),
		}, 0),
		handler:   h,
		httpAddr:  config.String("HTTP_ADDR", ":8089"),
		assetsDir: assetsDir,
		jwt:       auth.NewJWT(auth.RequireJWTSecret()),
	}, func() { _ = db.Close() }, nil
}

// Run 启动 HTTP 服务（阻塞）。
func (a *App) Run() error {
	if err := ensureDir(a.assetsDir); err != nil {
		return fmt.Errorf("create assets dir: %w", err)
	}

	mux := http.NewServeMux()
	mux.Handle("/metrics", observability.MetricsHandler())
	mux.Handle("/api/v1/health", a.healthH)
	a.handler.Register(mux)
	mux.Handle("/assets/", http.StripPrefix("/assets/", http.FileServer(http.Dir(a.assetsDir))))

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

// ensureDir 确保目录存在（0o750 权限来自配置路径）。
func ensureDir(dir string) error {
	return os.MkdirAll(dir, 0o750) //nolint:gosec // G703: dir 来自配置
}

// ginMode 返回 gin 运行模式：dev 用 debug，其余 release。
func ginMode() string {
	if strings.EqualFold(config.String("APP_ENV", ""), "dev") || strings.EqualFold(config.String("APP_ENV", ""), "development") {
		return gin.DebugMode
	}
	return gin.ReleaseMode
}
