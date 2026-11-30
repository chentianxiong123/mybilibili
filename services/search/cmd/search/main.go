package main

import (
	"strings"
	"context"
	"database/sql"
	"log"
	"net"
	"net/http"
	"os"

	_ "github.com/lib/pq"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	"mybilibili/pkg/abstraction"
	"mybilibili/pkg/auth"
	"mybilibili/pkg/observability"
	"mybilibili/pkg/common/logging"
	pb "mybilibili/pkg/pb"
	"mybilibili/search/internal/analytics"
	"mybilibili/search/internal/hot"
	"mybilibili/search/internal/profile"
	"mybilibili/search/internal/search"
	"github.com/gin-gonic/gin"
)

func main() {
	// 统一日志: LOG_DIR 未设置则 stdout(dev 不落盘), 设置则写 <LOG_DIR>/search.log(部署落盘)。
	logWriter := logging.New(logging.Options{Name: "search"})
	defer logWriter.Close()

	// 可观测性基座：zap 结构化日志（复用文件轮转 writer）、OTEL 链路、Prometheus 指标。
	cleanupObs, err := observability.InitWithWriter(context.Background(), "search", logWriter.Writer())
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
		httpAddr = ":8084"
	}

	grpcAddr := os.Getenv("GRPC_ADDR")
	if grpcAddr == "" {
		grpcAddr = ":9084"
	}

	redisAddr := os.Getenv("REDIS_ADDR")
	if redisAddr == "" {
		redisAddr = "localhost:6379"
	}
	rdb := redis.NewClient(&redis.Options{Addr: redisAddr})
	if err := rdb.Ping(ctxBackground()).Err(); err != nil {
		log.Printf("warning: failed to connect redis at %s: %v", redisAddr, err)
	} else {
		log.Printf("connected to redis at %s", redisAddr)
	}

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatalf("failed to open database: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("failed to ping database: %v", err)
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

	go func() {
		lis, err := net.Listen("tcp", grpcAddr)
		if err != nil {
			log.Fatalf("failed to listen gRPC: %v", err)
		}
		srv := grpc.NewServer()
		pb.RegisterSearchServiceServer(srv, search.NewGrpcServer(searchSvc))
		reflection.Register(srv)
		log.Printf("Search gRPC listening on %s", grpcAddr)
		log.Fatal(srv.Serve(lis))
	}()

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = "dev-secret-change-in-production"
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(`{"status":"ok"}`)) })
	mux.Handle("/metrics", observability.MetricsHandler())
	mux.HandleFunc("/api/v1/health", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(`{"status":"ok"}`)) })
	searchH.Register(mux)
	analyticsH.Register(mux)
	profileH.Register(mux)
	log.Printf("Search HTTP listening on %s", httpAddr)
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
		gin.WrapH(auth.IdentityMiddleware(auth.NewJWT(jwtSecret))(auth.AdminPathGuard(mux)))(c)
	})
	log.Fatal(observability.NewServer(httpAddr, engine).ListenAndServe())
}

func ctxBackground() context.Context {
	return context.Background()
}

// ginMode 返回 gin 运行模式：dev 用 debug，其余 release。
func ginMode() string {
	if strings.EqualFold(os.Getenv("APP_ENV"), "dev") || strings.EqualFold(os.Getenv("APP_ENV"), "development") {
		return gin.DebugMode
	}
	return gin.ReleaseMode
}
