package main

import (
	"strings"
	"context"
	"database/sql"
	"log"
	"net/http"
	"os"
	"path/filepath"

	_ "github.com/lib/pq"

	"mybilibili/pkg/auth"
	"mybilibili/pkg/observability"
	"mybilibili/pkg/common/logging"
	"mybilibili/studio/internal/studio"
	"github.com/gin-gonic/gin"
)

func main() {
	// 统一日志: LOG_DIR 未设置则 stdout(dev 不落盘), 设置则写 <LOG_DIR>/studio.log(部署落盘)。
	logWriter := logging.New(logging.Options{Name: "studio"})
	defer logWriter.Close()

	// 可观测性基座：zap 结构化日志（复用文件轮转 writer）、OTEL 链路、Prometheus 指标。
	cleanupObs, err := observability.InitWithWriter(context.Background(), "studio", logWriter.Writer())
	if err != nil {
		log.Printf("observability init degraded: %v", err)
	}
	defer cleanupObs()
	dsn := os.Getenv("PG_DSN")
	if dsn == "" {
		dsn = "postgres://postgres:postgres@localhost:5432/mybilibili?sslmode=disable"
	}
	httpAddr := os.Getenv("HTTP_ADDR")
	if httpAddr == "" {
		httpAddr = ":8089"
	}
	dataDir := os.Getenv("STUDIO_DATA_DIR")
	if dataDir == "" {
		dataDir = "/tmp/studio-data"
	}

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatalf("failed to open database: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("failed to ping database: %v", err)
	}

	repo := studio.NewRepository(db)
	svc := studio.NewService(repo)
	h := studio.NewHandler(svc)

	assetsDir := filepath.Join(dataDir, "assets")
	if err := os.MkdirAll(assetsDir, 0o750); err != nil { //nolint:gosec // G703: 来自配置
		log.Fatalf("create assets dir: %v", err)
	}

	mux := http.NewServeMux()
	mux.Handle("/metrics", observability.MetricsHandler())
	mux.HandleFunc("/api/v1/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"status":"ok"}`))
	})
	h.Register(mux)
	mux.Handle("/assets/", http.StripPrefix("/assets/", http.FileServer(http.Dir(assetsDir))))

	log.Printf("studio HTTP listening on %s, data dir %s", httpAddr, dataDir)
	// 吊销名单 / 刷新令牌防重放：Redis 抖动时降级为进程内，不影响可用性
	auth.LogSetupWarning(auth.SetupStoresFromEnv())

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
		gin.WrapH(auth.IdentityMiddleware(newJWT())(auth.AdminPathGuard(mux)))(c)
	})
	log.Fatal(observability.NewServer(httpAddr, engine).ListenAndServe())
}

// newJWT 构造验签器。secret 与 core 保持一致，缺失时回退开发默认值。
func newJWT() *auth.JWT {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = "dev-secret-change-in-production"
	}
	return auth.NewJWT(secret)
}

// ginMode 返回 gin 运行模式：dev 用 debug，其余 release。
func ginMode() string {
	if strings.EqualFold(os.Getenv("APP_ENV"), "dev") || strings.EqualFold(os.Getenv("APP_ENV"), "development") {
		return gin.DebugMode
	}
	return gin.ReleaseMode
}
