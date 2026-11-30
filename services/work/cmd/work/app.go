package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/lib/pq"

	"mybilibili/pkg/abstraction"
	"mybilibili/pkg/auth"
	"mybilibili/pkg/config"
	"mybilibili/pkg/observability"
	"mybilibili/work/internal/work"
)

// App 聚合 work 服务依赖：mq/storage/docStore/search/pool → pipeline + admin server。
type App struct {
	mq          abstraction.MessageQueue
	storage     abstraction.StorageService
	docStore    abstraction.DocumentStore
	search      abstraction.SearchEngine
	pool        *work.TranscoderPool
	aiClient    *work.AIClient
	pipeline    *work.Pipeline
	db          *sql.DB
	adminAddr   string
	adminAPI    *work.AdminAPI
	adminServer *http.Server
	baseCtx     context.Context
}

// NewApp 一次装配全部依赖，返回 cleanup 释放 db/mq 资源。
//
//nolint:contextcheck // 装配阶段沿用原有同步构造签名，ctx 仅作为 Run 的父上下文保存。
func NewApp(ctx context.Context) (*App, func(), error) {
	mqType := getEnv("MQ_TYPE", "nats")
	mqPath := getEnv("MQ_PATH", "/tmp/mybilibili-mq")
	natsURL := getEnv("NATS_URL", "nats://127.0.0.1:4222")

	mq, err := abstraction.NewMessageQueue(abstraction.MessageQueueConfig{Type: mqType, Path: mqPath, NATSURL: natsURL})
	if err != nil {
		log.Printf("message queue %q unavailable (fallback to file): %v", mqType, err)
		mq, err = abstraction.NewMessageQueue(abstraction.MessageQueueConfig{Type: "file", Path: mqPath})
		if err != nil {
			return nil, nil, fmt.Errorf("message queue fallback: %w", err)
		}
	}

	// 转码产物/音频/字幕/摘要统一持久化到 MinIO（对齐老项目存储链路）；
	// factory 的 minio 分支是未实现桩，这里直接使用真实实现 NewMinioStorageService。
	// 注意：本仓库 minio-go 不接受带 scheme 的 endpoint（会报 fully qualified paths），
	// 与 ai-service 一致使用 主机:端口 形式。
	minioCfg := abstraction.DefaultMinioConfig()
	minioCfg.Endpoint = "127.0.0.1:9000"
	minioCfg.PublicEndpoint = "127.0.0.1:9000"
	if v := config.String("MINIO_ENDPOINT", ""); v != "" {
		// minio-go 不接受带 scheme 的 endpoint，剥掉 http(s):// 前缀。
		minioCfg.Endpoint = stripScheme(v)
		minioCfg.PublicEndpoint = stripScheme(v)
	}
	if v := config.String("MINIO_ACCESS_KEY", ""); v != "" {
		minioCfg.AccessKey = v
	}
	if v := config.String("MINIO_SECRET_KEY", ""); v != "" {
		minioCfg.SecretKey = v
	}
	if v := config.String("MINIO_BUCKET", ""); v != "" {
		minioCfg.BucketName = v
	}
	storage, err := abstraction.NewMinioStorageService(minioCfg)
	if err != nil {
		return nil, nil, fmt.Errorf("storage: %w", err)
	}

	docStore, err := abstraction.NewDocumentStore(abstraction.DocumentStoreConfig{
		Type: getEnv("DOC_STORE_TYPE", "memory"),
		DSN:  getEnv("PG_DSN", ""),
	})
	if err != nil {
		return nil, nil, fmt.Errorf("doc store: %w", err)
	}

	search, err := abstraction.NewSearchEngine(abstraction.SearchEngineConfig{Type: getEnv("SEARCH_TYPE", "memory")})
	if err != nil {
		return nil, nil, fmt.Errorf("search: %w", err)
	}

	workDir := getEnv("WORK_DIR", "/tmp/work")

	// transcoder 池: 从 YAML 加载配置 (文件不存在则空池启动), 后台 goroutine 周期性探活
	cfgPath := getEnv("WORK_CONFIG_PATH", "/etc/mybilibili/transcoders.yaml")
	pool, err := work.NewTranscoderPool(cfgPath)
	if err != nil {
		return nil, nil, fmt.Errorf("transcoder pool: %w", err)
	}
	log.Printf("transcoder pool loaded: %d nodes from %s", len(pool.List()), cfgPath)

	aiBase := getEnv("AI_ADDR", "http://127.0.0.1:8088")
	aiClient := work.NewAIClient(aiBase)

	pipeline := work.NewPipeline(mq, storage, docStore, search, pool, aiClient, workDir)
	var db *sql.DB
	if dsn := getEnv("PG_DSN", ""); dsn != "" {
		if opened, err := sql.Open("postgres", dsn); err == nil {
			pipeline.SetDatabase(opened)
			db = opened
		}
	}

	// 启动 admin HTTP server (transcoder 节点管理 API)
	// 这些 /api/v1/admin/transcoders 路由原本注释写"由 traefik 网关鉴权"，
	// 但网关从未配置 forwardAuth，实测不登录即可增删转码节点——这里补上门禁。
	adminAddr := getEnv("ADMIN_HTTP_ADDR", ":8090")
	adminAPI := work.NewAdminAPI(pool)
	adminHandler := auth.IdentityMiddleware(auth.JWTFromEnv())(auth.AdminPathGuard(adminAPI.Handler()))
	// 可观测性中间件链：RequestID → 访问日志/指标 → panic 兜底。
	adminHandler = observability.Chain(adminHandler,
		observability.RequestIDHTTP,
		observability.AccessLogHTTP,
		observability.RecoveryHTTP,
	)
	adminServer := &http.Server{
		Addr:              adminAddr,
		Handler:           adminHandler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	return &App{
			mq:          mq,
			storage:     storage,
			docStore:    docStore,
			search:      search,
			pool:        pool,
			aiClient:    aiClient,
			pipeline:    pipeline,
			db:          db,
			adminAddr:   adminAddr,
			adminAPI:    adminAPI,
			adminServer: adminServer,
			baseCtx:     ctx,
		}, func() {
			if db != nil {
				_ = db.Close()
			}
			_ = mq.Close()
		}, nil
}

// Run 启动后台任务与 admin HTTP 服务（pipeline.Start 阻塞）。
func (a *App) Run() error {
	ctx, cancel := context.WithCancel(a.baseCtx)
	defer cancel()

	go func() {
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
		<-sig
		cancel()
	}()

	// 启动 transcoder 池后台健康检查
	a.pool.Start(ctx)
	defer a.pool.Stop()

	go func() {
		log.Printf("work admin API listening on %s", a.adminAddr)
		if err := a.adminServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("admin server: %v", err)
		}
	}()
	defer func() {
		shutCtx, shutCancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer shutCancel()
		_ = a.adminServer.Shutdown(shutCtx)
	}()

	log.Println("work service starting (orchestrator)")
	return a.pipeline.Start(ctx)
}

func getEnv(key, def string) string {
	if v := config.String(key, ""); v != "" {
		return v
	}
	return def
}

// stripScheme 去掉 http(s):// 前缀，供 minio-go 客户端使用（其不接受带 scheme 的 endpoint）。
func stripScheme(s string) string {
	for _, p := range []string{"https://", "http://"} {
		if len(s) > len(p) && s[:len(p)] == p {
			return s[len(p):]
		}
	}
	return s
}
