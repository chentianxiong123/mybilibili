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

	"mybilibili/msg-danmaku/internal/danmaku"
	"mybilibili/msg-danmaku/internal/message"
	"mybilibili/pkg/auth"
	"mybilibili/pkg/config"
	"mybilibili/pkg/observability"
	pb "mybilibili/pkg/pb"
)

// App 聚合 msg-danmaku 服务的全部依赖：db/redis → repo → service → handler。
type App struct {
	db               *sql.DB
	rdb              *redis.Client
	healthH          *observability.HealthHandler
	messageRepo      *message.MessageRepository
	notifBroadcaster *message.NotificationBroadcaster
	unreadCache      *message.UnreadCache
	danmakuH         *danmaku.HTTPHandler
	messageH         *message.MessageHTTPHandler
	httpAddr         string
	grpcAddr         string
	jwt              *auth.JWT
}

// NewApp 一次装配全部依赖，返回 cleanup 释放 db/redis 资源。
func NewApp(ctx context.Context) (*App, func(), error) {
	dsn := config.String("PG_DSN", "postgres://postgres:postgres@localhost:5432/mybilibili?sslmode=disable")
	httpAddr := config.String("HTTP_ADDR", ":8086")
	grpcAddr := config.String("GRPC_ADDR", ":9086")

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to open database: %w", err)
	}
	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, nil, fmt.Errorf("failed to ping database: %w", err)
	}

	danmakuRepo := danmaku.NewDanmakuRepository(db)
	danmakuBroadcaster := danmaku.NewDanmakuBroadcaster()
	danmakuSvc := danmaku.NewDanmakuService(danmakuRepo, danmakuBroadcaster)
	danmakuH := danmaku.NewHTTPHandler(danmakuSvc, danmakuBroadcaster)

	messageRepo := message.NewMessageRepository(db)
	notifBroadcaster := message.NewNotificationBroadcaster()

	// Redis 未读红点缓存（DB 仍为源真相）
	redisAddr := config.String("REDIS_ADDR", "localhost:6379")
	rdb := redis.NewClient(&redis.Options{Addr: redisAddr})
	unreadCache := message.NewUnreadCache(rdb, messageRepo, 0)

	jwtSecret := auth.RequireJWTSecret()
	jwt := auth.NewJWT(jwtSecret)

	messageH := message.NewMessageHTTPHandler(messageRepo, notifBroadcaster, unreadCache, jwt)

	return &App{
			db:  db,
			rdb: rdb,
			healthH: observability.NewHealthHandler(map[string]observability.HealthCheckFunc{
				"db":    observability.SQLPing(db),
				"redis": observability.RedisPing(rdb),
			}, 0),
			messageRepo:      messageRepo,
			notifBroadcaster: notifBroadcaster,
			unreadCache:      unreadCache,
			danmakuH:         danmakuH,
			messageH:         messageH,
			httpAddr:         httpAddr,
			grpcAddr:         grpcAddr,
			jwt:              jwt,
		}, func() {
			_ = rdb.Close()
			_ = db.Close()
		}, nil
}

// Run 启动 gRPC 与 HTTP 服务（阻塞）。
func (a *App) Run() error {
	go func() {
		lis, err := net.Listen("tcp", a.grpcAddr)
		if err != nil {
			log.Fatalf("failed to listen gRPC: %v", err)
		}
		srv := grpc.NewServer()
		pb.RegisterMsgDanmakuServiceServer(srv, message.NewGrpcServer(a.messageRepo, a.notifBroadcaster, a.unreadCache))
		reflection.Register(srv)
		log.Printf("MsgDanmaku gRPC listening on %s", a.grpcAddr)
		log.Fatal(srv.Serve(lis))
	}()

	mux := http.NewServeMux()
	mux.Handle("/metrics", observability.MetricsHandler())
	mux.Handle("/health", a.healthH)
	mux.Handle("/api/v1/health", a.healthH)
	a.danmakuH.Register(mux)
	a.messageH.Register(mux)
	var handler http.Handler = mux
	handler = auth.IdentityMiddleware(a.jwt)(auth.AdminPathGuard(mux))
	log.Printf("MsgDanmaku HTTP listening on %s", a.httpAddr)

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
	return observability.NewServer(a.httpAddr, engine).ListenAndServe()
}

// ginMode 返回 gin 运行模式：dev 用 debug，其余 release。
func ginMode() string {
	if strings.EqualFold(config.String("APP_ENV", ""), "dev") || strings.EqualFold(config.String("APP_ENV", ""), "development") {
		return gin.DebugMode
	}
	return gin.ReleaseMode
}
