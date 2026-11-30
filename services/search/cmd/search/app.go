package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	"mybilibili/pkg/abstraction"
	"mybilibili/pkg/auth"
	"mybilibili/pkg/config"
	"mybilibili/pkg/observability"
	pb "mybilibili/pkg/pb"
	"mybilibili/search/internal/analytics"
	"mybilibili/search/internal/hot"
	"mybilibili/search/internal/profile"
	"mybilibili/search/internal/search"
)

// App 聚合 search 服务依赖：db/redis → repo → service → handler，并持有 gRPC 地址。
type App struct {
	db         *sql.DB
	rdb        *redis.Client
	searchH    *search.Handler
	analyticsH *analytics.Handler
	profileH   *profile.Handler
	searchSvc  *search.Service
	httpAddr   string
	grpcAddr   string
	jwtSecret  string
}

// NewApp 一次装配全部依赖。
func NewApp(ctx context.Context) (*App, func(), error) {
	redisAddr := config.String("REDIS_ADDR", "localhost:6379")
	rdb := redis.NewClient(&redis.Options{Addr: redisAddr})
	if err := rdb.Ping(ctx).Err(); err != nil {
		// Redis 不可用时降级（搜索仍有 PG 兜底），不阻断启动。
		log.Printf("warning: failed to connect redis at %s: %v", redisAddr, err)
	} else {
		log.Printf("connected to redis at %s", redisAddr)
	}

	dsn := config.String("PG_DSN", "[CONNECTION_STRING]")
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		_ = rdb.Close()
		return nil, nil, fmt.Errorf("open db: %w", err)
	}
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		_ = rdb.Close()
		return nil, nil, fmt.Errorf("ping db: %w", err)
	}

	searchRepo := search.NewRepository(db)
	hotRepo := hot.NewRepository(rdb)
	searchSvc := search.NewService(searchRepo, hotRepo)
	searchH := search.NewHandler(searchSvc)

	analyticsRepo := analytics.NewRepository(db)
	analyticsSvc := analytics.NewService(analyticsRepo)
	analyticsH := analytics.NewHandler(analyticsSvc)

	docStore, _ := abstraction.NewDocumentStore(abstraction.DocumentStoreConfig{Type: "pg-jsonb", DSN: dsn})
	profileRepo := profile.NewRepository(docStore)
	profileSvc := profile.NewService(profileRepo)
	profileH := profile.NewHandler(profileSvc)

	return &App{
		db:         db,
		rdb:        rdb,
		searchH:    searchH,
		analyticsH: analyticsH,
		profileH:   profileH,
		searchSvc:  searchSvc,
		httpAddr:   config.String("HTTP_ADDR", ":8084"),
		grpcAddr:   config.String("GRPC_ADDR", ":9084"),
		jwtSecret:  config.String("JWT_SECRET", "dev-secret-change-in-production"),
	}, func() { _ = db.Close(); _ = rdb.Close() }, nil
}

// Run 启动 gRPC 与 HTTP 服务（阻塞在 HTTP）。
func (a *App) Run() error {
	go func() {
		lis, err := net.Listen("tcp", a.grpcAddr)
		if err != nil {
			// 原行为：gRPC 监听失败直接终止进程。
			log.Fatalf("failed to listen gRPC: %v", err)
		}
		srv := grpc.NewServer()
		pb.RegisterSearchServiceServer(srv, search.NewGrpcServer(a.searchSvc))
		reflection.Register(srv)
		if err := srv.Serve(lis); err != nil {
			log.Fatalf("gRPC serve: %v", err)
		}
	}()

	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(`{"status":"ok"}`)) })
	mux.Handle("/metrics", observability.MetricsHandler())
	mux.HandleFunc("/api/v1/health", func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(`{"status":"ok"}`)) })
	a.searchH.Register(mux)
	a.analyticsH.Register(mux)
	a.profileH.Register(mux)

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
		gin.WrapH(auth.IdentityMiddleware(auth.NewJWT(a.jwtSecret))(auth.AdminPathGuard(mux)))(c)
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
