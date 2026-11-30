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

	"mybilibili/msg-danmaku/internal/danmaku"
	"mybilibili/msg-danmaku/internal/message"
	"mybilibili/pkg/auth"
	"mybilibili/pkg/observability"
	"mybilibili/pkg/common/logging"
	pb "mybilibili/pkg/pb"
	"github.com/gin-gonic/gin"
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
	dsn := os.Getenv("PG_DSN")
	if dsn == "" {
		dsn = "postgres://postgres:postgres@localhost:5432/mybilibili?sslmode=disable"
	}

	httpAddr := os.Getenv("HTTP_ADDR")
	if httpAddr == "" {
		httpAddr = ":8086"
	}

	grpcAddr := os.Getenv("GRPC_ADDR")
	if grpcAddr == "" {
		grpcAddr = ":9086"
	}

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatalf("failed to open database: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("failed to ping database: %v", err)
	}

	danmakuRepo := danmaku.NewDanmakuRepository(db)
	danmakuBroadcaster := danmaku.NewDanmakuBroadcaster()
	danmakuSvc := danmaku.NewDanmakuService(danmakuRepo, danmakuBroadcaster)
	danmakuH := danmaku.NewHTTPHandler(danmakuSvc, danmakuBroadcaster)

	messageRepo := message.NewMessageRepository(db)
	notifBroadcaster := message.NewNotificationBroadcaster()

	// Redis 未读红点缓存（DB 仍为源真相）
	redisAddr := os.Getenv("REDIS_ADDR")
	if redisAddr == "" {
		redisAddr = "localhost:6379"
	}
	rdb := redis.NewClient(&redis.Options{Addr: redisAddr})
	defer rdb.Close() //nolint:errcheck // defer 关闭,忽略返回
	unreadCache := message.NewUnreadCache(rdb, messageRepo, 0)

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = "dev-secret-change-in-production"
	}
	jwt := auth.NewJWT(jwtSecret)

	messageH := message.NewMessageHTTPHandler(messageRepo, notifBroadcaster, unreadCache, jwt)

	go func() {
		lis, err := net.Listen("tcp", grpcAddr)
		if err != nil {
			log.Fatalf("failed to listen gRPC: %v", err)
		}
		srv := grpc.NewServer()
		pb.RegisterMsgDanmakuServiceServer(srv, message.NewGrpcServer(messageRepo, notifBroadcaster, unreadCache))
		reflection.Register(srv)
		log.Printf("MsgDanmaku gRPC listening on %s", grpcAddr)
		log.Fatal(srv.Serve(lis))
	}()

	mux := http.NewServeMux()
	mux.Handle("/metrics", observability.MetricsHandler())
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(`{"status":"ok"}`)) })
	mux.HandleFunc("/api/v1/health", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(`{"status":"ok"}`)) })
	danmakuH.Register(mux)
	messageH.Register(mux)
	var handler http.Handler = mux
	// 吊销名单 / 刷新令牌防重放：Redis 抖动时降级为进程内，不影响可用性
	auth.LogSetupWarning(auth.SetupStoresFromEnv())

	handler = auth.IdentityMiddleware(jwt)(auth.AdminPathGuard(mux))
	log.Printf("MsgDanmaku HTTP listening on %s", httpAddr)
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
	log.Fatal(observability.NewServer(httpAddr, engine).ListenAndServe())
}

// ginMode 返回 gin 运行模式：dev 用 debug，其余 release。
func ginMode() string {
	if strings.EqualFold(os.Getenv("APP_ENV"), "dev") || strings.EqualFold(os.Getenv("APP_ENV"), "development") {
		return gin.DebugMode
	}
	return gin.ReleaseMode
}
