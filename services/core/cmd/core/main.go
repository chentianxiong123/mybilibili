// Package main mybilibili core API 服务（HTTP + gRPC）。
//
// @title                       mybilibili Core API
// @version                     1.0
// @description                 B 站风格全栈视频平台核心 API（稿件/评论/收藏/用户）
// @host                        localhost:8080
// @BasePath                    /api/v1
// @schemes                     http https
// @securityDefinitions.apikey  BearerAuth
// @in                          header
// @name                        Authorization
package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"log"
	"net"
	"strings"
	"time"

	_ "github.com/lib/pq"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	"mybilibili/core/internal/admin"
	"mybilibili/core/internal/article"
	"mybilibili/core/internal/clients"
	"mybilibili/core/internal/comment"
	"mybilibili/core/internal/coreapi"
	"mybilibili/core/internal/creator"
	"mybilibili/core/internal/events"
	"mybilibili/core/internal/favorite"
	"mybilibili/core/internal/manuscript"
	"mybilibili/core/internal/moderation"
	"mybilibili/core/internal/portal"
	"mybilibili/core/internal/social"
	"mybilibili/core/internal/support"
	"mybilibili/core/internal/tracking"
	"mybilibili/core/internal/twofa"
	"mybilibili/core/internal/user"
	"mybilibili/core/internal/video"
	"mybilibili/pkg/abstraction"
	"mybilibili/pkg/auth"
	"mybilibili/pkg/common/logging"
	"mybilibili/pkg/common/middleware"
	"mybilibili/pkg/config"
	"mybilibili/pkg/observability"
	pb "mybilibili/pkg/pb"
)

// core 服务启动流程分四阶段：
//  1. 基础设施：日志 / 可观测性 / DB / 外部客户端
//  2. 依赖装配：repo → service → handler（setUp 注入外部依赖）
//  3. 路由注册：ServeMux + gin 中间件链
//  4. 服务启动：gRPC（后台） + HTTP（阻塞）
//
// 小型服务已抽出 app.go 的 App struct 做依赖聚合；本服务构造链较长，
// 保留在 main 内但用阶段注释分段，避免大范围改写引入回归。
func main() {
	// 统一日志: LOG_DIR 未设置则 stdout(dev 不落盘), 设置则写 <LOG_DIR>/core.log(部署落盘)。
	logWriter := logging.New(logging.Options{Name: "core"})
	defer logWriter.Close()

	// 可观测性基座：zap 结构化日志（复用上面的文件轮转 writer，避免双日志体系）、
	// OTEL 链路（设置 OTEL_EXPORTER_OTLP_ENDPOINT 才启用）、Prometheus 指标。
	// 初始化失败不阻断启动（内部降级到 slog）。
	cleanupObs, err := observability.InitWithWriter(context.Background(), "core", logWriter.Writer())
	if err != nil {
		log.Printf("observability init degraded: %v", err)
	}
	defer cleanupObs()

	dsn := config.String("PG_DSN", "postgres://postgres:postgres@localhost:5432/mybilibili?sslmode=disable")

	jwtSecret := auth.RequireJWTSecret()

	grpcAddr := config.String("GRPC_ADDR", ":9090")

	httpAddr := config.String("HTTP_ADDR", ":8080")

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatalf("failed to open database: %v", err)
	}
	defer db.Close()

	db.SetMaxOpenConns(20)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	if err := db.Ping(); err != nil {
		log.Fatalf("failed to ping database: %v", err)
	}
	log.Println("connected to database")

	if n, err := video.NewRepository(db).BackfillBVID(context.Background()); err != nil {
		log.Printf("bvid backfill failed: %v", err)
	} else if n > 0 {
		log.Printf("bvid backfilled %d videos", n)
	}

	userRepo := user.NewRepository(db)
	userSvc := user.NewService(userRepo, jwtSecret)
	userH := user.NewHandler(userSvc)

	manuscriptRepo := manuscript.NewManuscriptRepository(db)
	manuscriptSvc := manuscript.NewManuscriptService(manuscriptRepo, userRepo)
	manuscriptH := manuscript.NewManuscriptHandler(manuscriptSvc)

	commentRepo := comment.NewCommentRepository(db)
	commentSvc := comment.NewCommentService(commentRepo)
	commentH := comment.NewCommentHandler(commentSvc)

	interactionRepo := social.NewInteractionRepository(db)
	interactionSvc := social.NewInteractionService(interactionRepo)
	interactionH := interactionSvc

	msgDanmakuClient, err := clients.NewMsgDanmakuClient()
	if err != nil {
		log.Printf("messaging gRPC client unavailable: %v", err)
		msgDanmakuClient = nil
	}
	defer func() {
		if msgDanmakuClient != nil {
			msgDanmakuClient.Close()
		}
	}()

	commentSvc.SetDB(db)
	commentSvc.SetNotifier(msgDanmakuClient)
	// 接上后台可配的评论/回复限流阈值 + 违禁词内存缓存（后台"违禁词-安全设置"页）
	commentSvc.SetSecurityConfig(context.Background(), db)
	interactionSvc.SetDB(db)
	interactionSvc.SetNotifier(msgDanmakuClient)

	liveProxy := coreapi.NewLiveProxy()
	biliProxy := coreapi.NewBiliProxy()

	followRepo := social.NewFollowRepository(db)
	followSvc := social.NewFollowService(followRepo)
	followH := social.NewFollowHandler(followSvc, db, auth.NewJWT(jwtSecret))
	interactionSvc.SetFollowService(followSvc)

	dynamicRepo := social.NewDynamicRepository(db)
	dynamicSvc := social.NewDynamicService(dynamicRepo)
	collectRepo := social.NewCollectionRepository(db)
	collectSvc := social.NewCollectionService(collectRepo)
	shareRepo := social.NewShareRepository(db)
	socialH := social.NewSocialHandler(followSvc, dynamicSvc, collectSvc, shareRepo, db, auth.NewJWT(jwtSecret))

	videoRepo := video.NewRepository(db)

	minioCfg := abstraction.DefaultMinioConfig()
	// minio-go 不接受带 scheme 的 endpoint，剥掉 http(s):// 前缀。
	stripScheme := func(s string) string { return strings.TrimPrefix(strings.TrimPrefix(s, "https://"), "http://") }
	if v := config.String("MINIO_ENDPOINT", ""); v != "" {
		minioCfg.Endpoint = stripScheme(v)
		minioCfg.PublicEndpoint = stripScheme(v)
	} else {
		minioCfg.Endpoint = stripScheme(minioCfg.Endpoint)
		minioCfg.PublicEndpoint = stripScheme(minioCfg.PublicEndpoint)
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
	videoStorage, storageErr := abstraction.NewMinioStorageService(minioCfg)
	if storageErr != nil {
		log.Printf("WARN: minio storage unavailable: %v (banner upload will fallback to local only)", storageErr)
		videoStorage = nil
	} else {
		log.Printf("minio storage: endpoint=%s bucket=%s", minioCfg.Endpoint, minioCfg.BucketName)
	}

	videoSvc := video.NewService(videoRepo, videoStorage)
	videoH := video.NewHandler(videoSvc, videoStorage)

	adminRepo := admin.NewRepository(db)
	adminSvc := admin.NewService(adminRepo)
	adminH := admin.NewHandler(adminSvc, auth.NewJWT(jwtSecret))
	if err := adminRepo.InitPermissions(context.Background()); err != nil {
		log.Printf("WARN: init permissions: %v", err)
	}
	scheduler := admin.NewScheduler(adminSvc)
	adminH.SetScheduler(scheduler)
	go scheduler.Run(context.Background())
	userAdminH := user.NewUserAdminHandler(db, adminSvc, adminH, auth.NewJWT(jwtSecret))
	videoAdminH := video.NewAdminHandler(db)
	commentAdminH := comment.NewAdminHandler(db)
	moderationAdminH := moderation.NewAdminHandler(db)

	modRepo := moderation.NewRepository(db)
	modSvc := moderation.NewService(modRepo)
	modH := moderation.NewHandler(modSvc)

	aiClient, err := clients.NewAiClient()
	if err != nil {
		log.Printf("ai gRPC client unavailable: %v", err)
		aiClient = nil
	}
	defer func() {
		if aiClient != nil {
			aiClient.Close()
		}
	}()

	searchClient, err := clients.NewSearchClient()
	if err != nil {
		log.Printf("search gRPC client unavailable: %v", err)
		searchClient = nil
	}
	defer func() {
		if searchClient != nil {
			searchClient.Close()
		}
	}()

	supportRepo := support.NewRepository(db)
	supportSvc := support.NewService(supportRepo)
	supportH := support.NewHandler(supportSvc)

	userExtH := user.NewUserExtendHandler(userSvc)
	// 双因素认证：配置了 TWOFA_ENCRYPTION_KEY 才启用（fail-closed）。
	if twofaCfg, err := twofa.NewConfigFromEnv(); err != nil {
		log.Printf("WARN: 2FA 配置无效，功能关闭: %v", err)
	} else if twofaCfg.Enabled() {
		userExtH.SetTwoFA(twofaCfg, twofa.NewPGStore(db))
		log.Printf("INFO: 2FA (TOTP) 已启用")
	}
	manuscriptHTTPH := manuscript.NewManuscriptHTTPHandler(db, manuscriptSvc, commentSvc, interactionSvc)
	creatorCommentH := comment.NewCreatorCommentHTTPHandler(commentRepo, commentSvc, db)
	favoriteH := favorite.NewFavoriteHandler(db)
	genericInteractionH := social.NewGenericInteractionHandler(interactionRepo)

	mqType := config.String("MQ_TYPE", "nats")
	mqPath := config.String("MQ_PATH", "/tmp/mybilibili-mq")
	natsURL := config.String("NATS_URL", "nats://127.0.0.1:4222")
	mq, err := abstraction.NewMessageQueue(abstraction.MessageQueueConfig{Type: mqType, Path: mqPath, NATSURL: natsURL})
	if err != nil {
		log.Printf("message queue %q unavailable (fallback to file): %v", mqType, err)
		mq, _ = abstraction.NewMessageQueue(abstraction.MessageQueueConfig{Type: "file", Path: mqPath})
	}

	redisAddr := config.String("REDIS_ADDR", "127.0.0.1:6379")
	// healthRedis 专供 /api/v1/health 的 Redis Ping（CacheStore 接口无 Ping）。
	// 连接失败不阻断启动：健康端点会据此返回 degraded / 503。
	healthRedis := redis.NewClient(&redis.Options{Addr: redisAddr})
	defer func() { _ = healthRedis.Close() }()

	cacheStore, err := abstraction.NewCacheStore(abstraction.CacheStoreConfig{Type: "redis", Addr: redisAddr})
	if err != nil {
		log.Printf("redis cache unavailable (fallback to memory): %v", err)
		cacheStore, _ = abstraction.NewCacheStore(abstraction.CacheStoreConfig{Type: "memory"})
	}
	userSvc.SetCacheStore(cacheStore)
	manuscriptSvc.SetCacheStore(cacheStore)
	commentSvc.SetCacheStore(cacheStore)
	// 评论/回复限流走共享 Redis，多副本共用同一份滑动窗口计数。
	commentSvc.SetRateLimitRedis(healthRedis)

	// 埋点：按 IP 限流（Redis 共享计数），批量 INSERT 落 user_events。
	trackingLimiter := tracking.NewIPLimiter(time.Minute, config.Int("TRACK_RATE_LIMIT", 60))
	trackingLimiter.SetRedis(healthRedis)
	trackingH := tracking.NewHandler(db, trackingLimiter)

	eventPublisher := events.NewEventPublisher(mq)

	manuscriptAdminH := manuscript.NewManuscriptAdminHandler(db)
	manuscriptAdminH.SetPermChecker(adminH)
	videoProcessAdminH := manuscript.NewVideoProcessAdminHandler(db)
	manuscriptAdminH.SetEventPublisher(eventPublisher)
	interactionSvc.SetEventPublisher(eventPublisher)

	go func() {
		ch, err := mq.Subscribe(context.Background(), "video-publish-topic", "auto-publish")
		if err != nil {
			log.Printf("auto-publish subscribe: %v", err)
			return
		}
		for msg := range ch {
			var evt struct {
				ManuscriptID int64 `json:"manuscript_id"`
				VideoID      int64 `json:"video_id"`
			}
			json.Unmarshal(msg.Payload, &evt)
			if evt.ManuscriptID == 0 {
				// FINDING-051 修复：处理完成后显式 Ack（此前投递前 Ack → at-most-once）。
				_ = mq.Ack(context.Background(), "video-publish-topic", msg)
				continue
			}
			var remaining int
			_ = db.QueryRow(`SELECT COUNT(*) FROM videos WHERE manuscript_id = $1 AND process_status != 5`, evt.ManuscriptID).Scan(&remaining)
			if remaining == 0 {
				_, _ = db.Exec(`UPDATE manuscripts SET status = 3 WHERE id = $1 AND status = 0`, evt.ManuscriptID)
				log.Printf("auto-published manuscript %d (all videos completed)", evt.ManuscriptID)
			}
			_ = mq.Ack(context.Background(), "video-publish-topic", msg)
		}
	}()

	// 订阅 media worker 的处理进度，回写 videos 表（process_status/stage/progress/has_subtitle/has_summary）
	go func() {
		ch, err := mq.Subscribe(context.Background(), "video-process-progress-topic", "core-writer")
		if err != nil {
			log.Printf("progress subscribe: %v", err)
			return
		}
		for msg := range ch {
			var evt struct {
				VideoID      int64  `json:"video_id"`
				ManuscriptID int64  `json:"manuscript_id"`
				Stage        string `json:"stage"`
				StageText    string `json:"stage_text"`
				Progress     int32  `json:"progress"`
				Status       int32  `json:"status"`
				Done         bool   `json:"done"`
				Error        string `json:"error"`
				IsVertical   int32  `json:"is_vertical"`
			}
			json.Unmarshal(msg.Payload, &evt)
			if evt.VideoID == 0 {
				_ = mq.Ack(context.Background(), "video-process-progress-topic", msg)
				continue
			}
			// 转码时探测出的横竖屏方向（>=0 表示已设置）
			if evt.IsVertical >= 0 {
				_, _ = db.Exec(`UPDATE videos SET is_vertical = $1 WHERE id = $2`, evt.IsVertical, evt.VideoID)
			}
			stage := evt.Stage
			if stage == "failed" {
				_, _ = db.Exec(`UPDATE videos SET process_status = $1, process_stage = 'FAILED', process_error = $2, updated_at = NOW() WHERE id = $3`,
					evt.Status, evt.Error, evt.VideoID)
				_ = mq.Ack(context.Background(), "video-process-progress-topic", msg)
				continue
			}
			_, _ = db.Exec(`UPDATE videos SET process_status = $1, process_stage = $2, process_progress = $3, updated_at = NOW() WHERE id = $4`,
				evt.Status, stage, evt.Progress, evt.VideoID)
			if evt.Done {
				switch stage {
				case "subtitle":
					_, _ = db.Exec(`UPDATE videos SET has_subtitle = 1 WHERE id = $1`, evt.VideoID)
				case "summary":
					_, _ = db.Exec(`UPDATE videos SET has_summary = 1 WHERE id = $1`, evt.VideoID)
				}
			}
			_ = mq.Ack(context.Background(), "video-process-progress-topic", msg)
		}
	}()

	// 订阅同一进度主题（独立消费组），转发给转码流水线看板的 SSE 客户端
	go func() {
		ch, err := mq.Subscribe(context.Background(), "video-process-progress-topic", "admin-sse")
		if err != nil {
			log.Printf("admin-sse subscribe: %v", err)
			return
		}
		for msg := range ch {
			var evt struct {
				VideoID      int64  `json:"video_id"`
				ManuscriptID int64  `json:"manuscript_id"`
				Title        string `json:"title"`
				Stage        string `json:"stage"`
				StageText    string `json:"stage_text"`
				Progress     int32  `json:"progress"`
				Status       int32  `json:"status"`
				Done         bool   `json:"done"`
				Error        string `json:"error"`
			}
			json.Unmarshal(msg.Payload, &evt)
			if evt.VideoID == 0 {
				_ = mq.Ack(context.Background(), "video-process-progress-topic", msg)
				continue
			}
			videoProcessAdminH.Hub().Broadcast(manuscript.ProgressEvt(evt))
			_ = mq.Ack(context.Background(), "video-process-progress-topic", msg)
		}
	}()

	interactionSvc.SetProfileRecorder(clients.NewHTTPProfileRecorder())

	commentSvc.SetReviewService(aiClient)

	publicAPIH := comment.NewPublicAPIHandler(commentSvc, db)

	adminContentH := moderation.NewAdminContentHandler(db)

	articleH := article.NewHandler(db)
	articleH.SetNotifier(msgDanmakuClient)
	articleAdminH := article.NewAdminHandler(db)
	articleAdminH.SetPermChecker(adminH)

	creatorH := creator.NewHandler(creator.NewService(creator.NewRepo(db)))
	creatorH.SetPermChecker(adminH)

	// 吊销名单 / 刷新令牌防重放：Redis 抖动时降级为进程内，不影响可用性
	auth.LogSetupWarning(auth.SetupStoresFromEnv())

	coreapi.StartHTTPServerWithHealth(httpAddr, auth.NewJWT(jwtSecret),
		observability.NewHealthHandler(map[string]observability.HealthCheckFunc{
			"db":    observability.SQLPing(db),
			"redis": observability.RedisPing(healthRedis),
		}, 0),
		liveProxy, biliProxy, followH, socialH, videoH, adminH, modH,
		supportH, userExtH, favoriteH,
		creatorCommentH, manuscriptHTTPH, publicAPIH, genericInteractionH,
		userAdminH, manuscriptAdminH, videoAdminH, commentAdminH, moderationAdminH,
		adminContentH,
		videoProcessAdminH,
		articleH, articleAdminH,
		creatorH,
		social.NewSearchHistoryHandler(cacheStore, auth.NewJWT(jwtSecret)),
		admin.NewIPBlacklistHandler(adminSvc, auth.NewJWT(jwtSecret)),
		trackingH, portal.NewHandler(portal.NewRepository(db), adminH))

	lis, err := net.Listen("tcp", grpcAddr)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	srv := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			middleware.Recovery,
			middleware.Logging,
			middleware.Timeout(10*time.Second),
		),
	)

	pb.RegisterUserServiceServer(srv, userH)
	pb.RegisterManuscriptServiceServer(srv, manuscriptH)
	pb.RegisterCommentServiceServer(srv, commentH)
	pb.RegisterInteractionServiceServer(srv, interactionH)
	reflection.Register(srv)

	log.Printf("gRPC listening on %s, HTTP/SSE listening on %s", grpcAddr, httpAddr)
	if err := srv.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
