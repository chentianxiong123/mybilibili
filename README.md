# mybilibili · 仿哔哩哔哩全栈项目

一套完整仿 B 站的视频社区平台，覆盖用户端 Web（Nuxt 4，SPA）、管理后台、移动 H5、Android WebView 多端（Flutter / NativeScript 客户端已废弃，移入 `experimental/`）。**当前主体为 Go 微服务架构**，容器化部署在三机 k3s 集群（部署机 + 开发机 + 边缘 Worker）。

## 三个版本

本项目完整实现过三代架构，代码均保留在仓库中：

| 版本 | 后端技术 | 状态 | 代码位置 |
|---|---|---|---|
| **Go 微服务**（当前主线） | Go + gRPC + NATS JetStream | ✅ 运行中 | `services/`、`shared/` |
| **Java 微服务**（历史） | Spring Cloud + Nacos + RocketMQ | 存档 | `experimental/old-java-arch/springboot3/`、`experimental/old-java-arch/microservices/` |
| **Java 单体**（历史） | Spring Boot + MyBatis + Redis + ES | 存档 | `experimental/old-java-arch/java/` |

> 三代版本功能域一致（投稿/弹幕/直播/AI 等），演进方向是**技术栈现代化 + 资源效率 + 高可用**。详见 [Java 版本演进历史](./docs/Java版本-SpringCloud微服务历史.md)。

### Go 版 vs Java 微服务版

同为微服务形态，Go 版针对同域功能做了**极致的资源效率**改造，尤其适合边缘/轻量部署（本项目的 k3s 集群：

| 维度 | **Go 版（当前）** | Java 微服务版（历史） |
|---|---|---|
| **内存占用** | **极低**：单服务常驻内存 ≈ **几十 MB 级**，静态编译无 JVM 开销 | **高**：每个服务挂 JVM（堆 + 元空间 + GC 预留）通常数百 MB 起步 |
| **部署资源** | 10 个服务在 3 机 k3s 轻松多副本冗余，2 副本 × 10 服务容器总量可控 | 同数量服务多副本内存开销翻几倍，轻量机难以承受 |
| **启动速度** | **毫秒级**启动（原生编译），滚动更新秒级完成 | JVM 冷启动秒级~十秒级，回滚/扩展慢 |
| **镜像体积** | 单二进制静态编译，镜像 **几十 MB 量级**（多阶段构建） | JRE + 依赖 + 类库，镜像 GB 级 |
| **运行时依赖** | 无 GC 停顿、可预测延迟，天然适合长连接/高并发 IO | JVM GC 停顿 + 内存压力调优复杂 |
| **基础设施** | PostgreSQL + NATS JetStream（轻量）+ Redis，全主从/集群化 | MySQL + RocketMQ + Nacos，各自常驻内存开销大 |
| **脚手架** | golangci-lint + 架构/配置/安全门禁脚本 + 逐模块单测，编译期类型/接口安全 | 运行时较多（反射/代理，MyBatis/Spring 容器） |
| **演进价值** | 保留 Java 版全部业务模型，去除重运行时 | 全业务域 + AI + 直播全栈的**功能原型**沉淀 |

> **一句话**：功能完整性继承自 Java 版，但要跑在 3 台轻量机上并做多副本高可用，需要 **Go 这种低内存、快启动的静态二进制**——这也是本项目迁移到 Go 的核心动力。

## 目录结构

```
mybilibili/
├── services/                 # Go 后端（core/search/msg-danmaku/live/ai/work/bili-proxy/transcoder；studio 已废弃仍在链路）
├── shared/                   # Go 公共包（auth/httputil/pb 客户端等）
├── proto/                    # gRPC 定义
├── contracts/                # OpenAPI 契约
├── sql/                      # PostgreSQL 迁移（按编号递增）
├── web/
│   ├── user/                 # 用户端 Nuxt 4（app/ + server/api 反向代理）
│   └── admin/                # 管理后台 Vue3 + Vite + Element Plus
├── mobile/                   # wap / webview（活跃端）
├── experimental/             # 实验性/存档区（不参与构建/CI/部署，不维护）
│   ├── mobile-flutter/       # Flutter 客户端（已废弃）
│   ├── mobile-ns/            # NativeScript+Vue 客户端（已废弃）
│   ├── web-next-old/         # 旧用户端历史快照（存档）
│   └── web-teriteri-reference/ # 原版 UI 对照（存档）
├── dev/                      # 本地 docker compose（17 个容器）
├── deploy/                   # k3s manifests + 数据库备份 + SRS
├── scripts/                  # test.sh / build.sh / frontend.sh 等
├── docs/                     # 协作文档 + 架构演进与踩坑
└── experimental/             # 实验性/存档区（不参与构建/CI/部署，不维护）
```

## 本地开发（Docker Compose）

```bash
cd dev && docker compose up -d      # 首次会拉镜像/构建；共 17 个容器
docker compose ps                   # 全部 running 即就绪
docker logs -f mybilibili-core      # Go 服务（air 监听 .go 改动自动重建）
docker logs -f mybilibili-web       # Nuxt（容器内 :3200，由 traefik 转发到 80）
```

| 入口 | 地址 |
|---|---|
| 用户端 | http://localhost/ |
| 管理后台 | http://localhost/admin/ |
| 移动 H5 | http://localhost/wap/ |
| Traefik Dashboard | http://localhost:8082/ |

| 依赖 / 账号 | 值 |
|---|---|
| PostgreSQL 16 | `localhost:15432`，`postgres/postgres`，库 `mybilibili` |
| Redis | `localhost:16379` |
| MinIO | API `localhost:19000`，控制台 `localhost:19001`（minioadmin/minioadmin） |
| 测试用户 | `string` / `123456` |
| 管理后台 | `super_admin` / `admin123` |

```bash
# 前端类型检查（必须在容器内）
docker exec -w /app mybilibili-web bun node_modules/vue-tsc/bin/vue-tsc.js --noEmit
# 测试
bash scripts/test.sh frontend     # web/user + web/admin vitest
bash scripts/test.sh backend      # 逐 Go 模块 go test
```

> 容器配置为 `restart: no`，机器重启后不会自启，重新 `docker compose up -d` 即可。
> 改 `nuxt.config.ts` 会触发 dev server 重启，期间 traefik 短暂 503 属正常。

## 架构

### 前端 / 客户端

| 端 | 技术栈 | 说明 |
|---|---|---|
| **Web 用户端** (`web/user`) | Nuxt 4（`ssr: false`，SPA 模式） | 主站，traefik 按路径分流；`server/api/[...path].ts` 做前端 URL → Go 后端代理 |
| **管理后台** (`web/admin`) | Vue3 + Vite + Element Plus | 运营/内容管理后台，路径 `/admin/`，端口 3100 |
| **UI 组件库** (`web/user/packages/ui`) | 自研组件库 | 多端共享 |
| **移动 H5** (`mobile/wap`) | Vue3 + Vite | 手机浏览器版，base `/wap/`，端口 5174 |
| **Flutter App** (`experimental/mobile-flutter`) | Flutter | **已废弃** — 已移入 `experimental/`，不维护 |
| **NativeScript** (`experimental/mobile-ns`) | NativeScript + Vue | **已废弃** — 已移入 `experimental/`，不维护 |
| **Android WebView** (`mobile/webview`) | Kotlin WebView 壳 | 包 H5 的原生壳 |

### 后端（Go 微服务，`services/`）

| 服务 | 职责 | 关键能力 |
|---|---|---|
| **core-service** | 核心服务 | 用户/鉴权/分类/稿件/视频/评论/弹幕管理/动态/收藏/关注/历史/互动/分享/审核/举报/违禁词/客服工单/运营统计/定时与运营任务/SSE，HTTP :8080 + gRPC :9090 |
| **search-service** | 搜索/推荐/画像 | 视频/用户搜索、搜索建议、热搜榜、推荐(for-you/热门/相关)、创作者统计、用户画像、搜索引擎索引管理，:8084/:9084 |
| **msg-danmaku-service** | 弹幕/消息 | 弹幕(发送/获取/趋势/管理)、私信会话、@/点赞/回复/系统通知、未读数、SSE 弹幕与通知推送，:8086/:9086 |
| **live-service** | 直播 | 直播间 CRUD/开播停播状态/定时开播、SRS hook、WebSocket 房间会话、连麦(麦位/音视频)，:8087 |
| **ai-service** | 字幕/AI 中心 | 字幕(生成/上传/SRT导入/扫描/默认)、AI 摘要、AI 审核(评论/回复/举报/内容)、AI 助手对话、AI 客服技能与路由、用量统计，:8088/:9088 |
| **studio-service** | 创作中心 | 素材上传、导出任务，:8089。**已废弃，不再维护**（功能极简 298 行，仍可构建/部署但无后续开发） |
| **bili-proxy-service** | B 站代理 | 链接解析、流代理，对接真实 B 站数据源，:8091 |
| **work-service** | 编排/任务 | NATS 订阅视频处理流水线：转码/抽音/生成字幕/AI 摘要，自动链式编排 + 进度上报 |
| **transcoder-service** | 转码服务 | 视频方向检测/转码/抽音 |
| **minio** | 对象存储 | 封面/头像/稿件/视频文件 |

服务间通过 **gRPC** 通信（`proto/` 定义），异步任务走 **NATS JetStream**。HTTP 路由按 path 由 **Traefik** 分发（开发环境读 Docker labels，生产用 IngressRoute），JWT 由各后端服务自行验证。

### 基础设施

| 组件 | 方案 | 拓扑 |
|---|---|---|
| **容器编排** | k3s | 3 节点：部署机(fnos 控制面) + 开发机(laptop) + 边缘 Worker，pod CIDR 192.168.100.0/22，service CIDR 192.168.104.0/24 |
| **数据库** | PostgreSQL 16 | 主从流复制：primary=fnos，replica=laptop |
| **缓存** | Redis | 主从：master=fnos，replica=laptop |
| **消息队列** | NATS JetStream | 3 副本 StatefulSet 集群 |
| **对象存储** | MinIO | 存储 images/manuscripts/avatars |
| **入口** | Traefik | 统一 IngressRoute，按 path 路由 + 限流/压缩/安全头/静态缓存 |
| **流媒体** | SRS | 直播/视频流服务 |
| **数据库备份** | `deploy/db/*.sql.gz` | 全量备份 |

### 部署布局（`deploy/k3s/base/`）

- `infra.yaml`：PostgreSQL 主从、Redis 主从、NATS StatefulSet 集群、MinIO
- `backend.yaml`：8 个业务 Deployment（core/ai/bili/live/msg-danmaku/search/studio/work），多数 `replicas: 2` 跨节点分布（work 为单副本）；transcoder 不容器化，裸跑宿主机
- `frontend.yaml`：web/admin 双副本；SSR 上游由 `CORE_HOST/SEARCH_HOST/MSG_HOST/LIVE_HOST` 指向集群 Service
- `ingress.yaml`：Traefik IngressRoute + Middleware（限流、压缩、安全头、静态缓存）
- `networkpolicy.yaml`：业务 Pod 基础网络隔离（ingress 仅 traefik/同 namespace，egress 到 infra/DNS/外部依赖）
- `pg-entrypoint.sh` / `pg-entrypoint.yaml`：PG 主从初始化与 pg_hba 授权
- `kustomization.yaml` + `config/*.env`：配置集中管理（common + prod 差异）；凭据一律运维手工创建 Secret，不在仓库内

- `observability/`：独立可观测性栈——Loki + Promtail（日志检索，7d 保留）+ Tempo（链路追踪，7d 保留）。详见 `deploy/k3s/observability/README.md`（LogQL 查询示例、Tempo 接入、日志/trace 关联）。

**部署顺序**：必须先 `kubectl apply -k deploy/k3s/observability` 创建 Tempo/Loki Service，再执行 `kubectl apply -k deploy/k3s/overlays/prod`（含 Traefik CRD）；`base/config/prod.env` 中的 `OTEL_EXPORTER_OTLP_ENDPOINT=http://tempo:4317` + `OTEL_EXPORTER_OTLP_INSECURE=true` + `OTEL_SAMPLE_RATE=0.1` 依赖该 Service，Service 缺失时 tracing 会持续重连（服务本身仍能启动）。Secret 创建步骤见 `deploy/k3s/README.md`。

开发环境用 `dev/docker-compose.yml` 一键起 17 个容器（见上文「本地开发」）。

## 功能清单

> 以下功能点逐一列出（后端按 `services/` 各服务注册的全部 HTTP/gRPC 端点 + 73 张数据表 + 前端各端页面组件整理，详见服务路由章节）。

### 1. 账号与用户体系（core-service：user / auth）
- 注册、登录、登出，JWT 签发与刷新（`/user/token/refresh`）、`/auth/verify` 鉴权验证
- 邮箱验证码（`/user/email/code`、`/user/email/verify`）
- 忘记密码 / 重置（`/user/password/forgot`）
- 图形/行为验证码（`/captcha/`）
- 用户资料：昵称、头像（`/user/me/avatar`）、性别、生日、简介、个性签名等
- 默认头像获取（`/user/default-avatar`）、批量用户信息（`/user/batch`）
- 看空间隐私设置（`/user/privacy/`）、消息偏好设置（`/user/settings/message`）、创作者设置（`/user/settings/creator`）
- 兴趣标签（`/user/tags`）、个人标签管理
- **经验等级系统**（`user/experience.go`）：按公式 `floor(100*level^1.8)` 升级，完成任务/行为自动 AwardExperience，跨阈值自动升级并结转经验
- 我的信息（`/user/me`）、登录日志（`/user/login-logs` 及计数）、钉钉/置顶视频（`/user/pinned-video`）

### 2. 首页与内容分发（core + search）
- 顶部导航（首页 / 直播 / 分区 / 搜索 / 投稿 / 消息）
- 轮播 Banner 管理（`banner-images/home` 多张 + `banner-images/background` 背景大图），运营可配 `sortOrder`/`status`/`type`
- 普通 Banner 位（`/banner/`）
- 推荐流：热门（`/recommend/hot`）+ **个性推荐**（`/recommend/for-you`）+
- **相关推荐**（`/recommend/related/`，稿件详情页"相关推荐"）
- 分类体系（`/category/`）：多级分类、分类下内容

### 3. 视频、稿件与发布流水线（core + work + transcoder + studio）
- 稿件（manuscript）齐全的 CRUD（`/manuscript/`），含 `video_tags`、`videos` 多视频、封面、分 P
- **分块断点上传**（前端 `useChunkedManuscriptUpload`：切片上传、进度、续传）
- **视频处理流水线**（NATS JetStream 驱动，`work-service/pipeline.go`）：
  转码（方向检测/转码）→ 抽音频 → 生成字幕（ASR）→ **AI 智能摘要**，`AutoChain` 自动链式处理，进度走 **SSE**（`/video/process/sse/`）
- 转码服务（`/transcode`）：方向检测、转码、抽音（transcoder-service）
- 稿件审核状态机（`manuscript_status_events`）、编辑版本（`manuscript_edit_versions`）、每日指标（`manuscript_daily_metrics`）
- 视频信息获取（`/video/`）、观看历史（`watch_history`，记录播放进度 `progress_seconds`、续播）
- 上传会话（`upload_sessions`）、素材上传（`/studio/assets/upload`）、导出任务（`/studio/export-tasks`）
- 视频处理管理端点（`/video/process/admin/*`：当前任务、队列、统计、SSE 流）
- 分享（`/share/`）：不同渠道分享计数（channel + ip 追踪）

### 4. 互动体系（core：interaction / favorite / follow / comment）
- 点赞/取消、批量点赞计数（`/interaction/`、`/comment/batch-like-counts`）
- 收藏：收藏夹（`favorite_folders`）创建/编辑/删除，收藏稿件（`favorite_folder_videos`），`/favorites/check` 判断是否已收藏，`/favorites/list` 收藏列表
- 关注/粉丝：关注、取关、关注检查、我的粉丝/关注列表（`/follow/me/followers`、`/follow/me/following`）、用户粉丝/关注（`/follow/user/`）
- 评论系统（comment）：发表评论（`/comment/add`）、回复（`/comment/reply`）、评论列表、回复列表、评论/回复点赞（`/comment/{id}/like`）
  - 评论限流（`comment_rate_limit.go`）、评论审核状态、创作者视角评论管理（`/creator/comments`）、公开 API（`public_api_handler.go`）

### 5. 动态与社区（core：social / dynamic）
- 动态发布/删除、关注动态流（`/dynamic/all`）
- 动态点赞（`/dynamic/like/`）、分享（`/dynamic/share/`）
- 动态评论（发布/删除/列表/回复/点赞/计数，`/dynamic/comment/*`）
- 交互记录（`user_interactions`）、点赞关系

### 6. 搜索与发现（search-service）
- **多路搜索**：视频搜索（`/search/videos`）、用户搜索（`/search/users`）、搜索建议（`/search/suggest`）
- 热搜：榜单（`/search/hot`、`/search/hot/rank`）、关键词获取/删除/自增热度/分数、过期清理（`/hot/clean-expired`）
- 推荐：热门 `for-you`、相关、创作者推荐
- **推荐位配置**（`/search/admin/recommend-config` 管理 + 重置）
- **搜索引擎索引管理**：全量重建、增量、刷新、状态、校验、批量索引（`/search/admin/index/*`）
- 创作统计（search-service）：
  - 创作者总览（`/creator/stats/overview`）、粉丝排行（`fans-ranking`）、粉丝趋势（`fans-trend`）、稿件趋势（`manuscript-trend`）、最新评论（`latest-comments`）、总趋势（`trend`）、榜单（`ranking`）
- **用户画像**（`/profile/`、`/profile/record/`，`clients/profile_recorder.go`）

### 7. 消息与通知（msg-danmaku-service）
- **私信会话**：会话列表（`/message/conversations`）、会话内消息（`/message/conversations/`）、指定用户会话（`/message/user/`）、发送（`/message/send`）
- 未读：未读数（`/message/unread`）、未读统计（`/message/unread/counts`）、按会话未读（`/message/conversation/unread/`）、批量已读（`/message/batch/read`）
- **通知类型**：@提及（`/message/at`）、点赞（`/message/likes`）、回复（`/message/replies`）、系统通知（`/message/system`）、通知落库（`notifications` 表）
- 消息设置（`/message/settings`，开关各类型通知）
- **SSE 实时推送**：弹幕流（`/sse/danmaku`）、通知流（`/sse/notification`）、视频处理进度（core `/video/process/sse/`）
- 弹幕：发送（`/danmaku/send`）、按视频获取（`/danmaku/video/`）、批量计数（`/danmaku/batch-count`）、趋势（`/danmaku/trend`）、创作者弹幕管理（`/creator/danmaku/`）
- 管理端点：弹幕审核（msg-danmaku 的 `/message/admin/`）

### 8. 直播（live-service + 前端全量 composables）
- 直播间管理：创建/详情/按主播查询/分页列表/更新/开播-停播状态（`/live/room*`）
- **定时开播**（`ScheduleRoom`，设置 scheduledAt）、直播状态机（`RoomStatusLive` 等）、SRS 事件回调（`/live/srs/hook`：推流通知自动置为开播/停播）
- 直播管理后台（`/live/admin/`）
- 直播间 WebSocket 会话（`live_ws.go`）：房间内实时消息
- **连麦系统**（`linkmic.go` + `linkmic_handler.go` + `live_linkmic`/`live_seats` 表）：
  - **麦位管理**：seat_index 位置、加入/离开、静音（muted）、状态
  - **WebRTC 基础 P2P 网格**（前端 `usePeerConnectionMesh`：offer/answer/ice-candidate、ICE 重启重协商）
  - **WHIP 协议推流**（`useWhipPublisher`，连接 SRS 的 `/rtc/v1/whip/stream/`，`getDisplayMedia` 支持**屏幕共享**）
- 直播推流房间（`/live/push`）：开播设置（`useLivePushRoomSetup`）、房间控制（`useLivePushRoomControls`：麦克风/摄像头/Mute/开播）、观众监控（`useLivePushAudienceMonitor`：实时在线人数）
- 观众端直播间（LiveRoomView）：播放器（`useLiveRoomPlayer`：清晰度、直播/回放 Tab、回放列表与播放）、关注（`useLiveRoomFollow`）、实时数据（`useLiveRoomRealtime`：在线人数、房间消息）、互动（`useLiveRoomInteractions`）、会话（分享房间、离线房间状态判断 `isOfflineRoomStatus`）
- 直播列表/分区（`/live/rooms`、`/live/room/list`，wap live/Area、live/List）

### 9. 消息中心 + AI 客服（web 端 message + ai-service）
- 消息中心分类型页签（私信/提及/回复/点赞/系统/通知）
- **AI 聊天助手**（AiChatWindow）、**AI 客服技能系统**（ai-service skills）：
  - 技能 CRUD（`/ai/skills`、`/ai/skills/`）、客服技能默认技能（`/ai/skills/customer-service/defaults`）
  - 客服路由（`/ai/skills/customer-service/route` 及 route-test 测试）
  - AI 客服对话（`/ai/customer/chat`）、会话历史（`/ai/customer/history/`）、转人工（`/ai/customer/transfer`）、专家座席（`/ai/customer/`）
- AI 助手对话（`/ai/assistant/send`）、AI 会话/消息落库（`ai_sessions`、`ai_chat_messages`）
- AI 技能绑定（`/ai/bindings/`）、配置管理（`/ai/configs/`、配置测试）、用量统计（`/ai/usage/`，`ai_usage_logs` 按月分区）

### 10. AI 能力中心（ai-service）
- **字幕全链路**：
  - 生成字幕（`/subtitle/generate`，ASR）
  - 字幕上传（`/subtitle/upload`、`/subtitle/upload-srt`、Srt 导入）
  - 系统字幕导入（`/subtitle/import-system`）、待处理队列（`/subtitle/pending`）、扫描（`/subtitle/scan/`）、设为默认（`/subtitle/set-default`）、按视频查（`/subtitle/video/`）、全部视频（`/subtitle/videos`）
- **AI 内容审核**：评论审核（`/ai/review/comment`）、回复审核（`/ai/review/reply`）、举报审核（`/ai/review/report`）、内容审核（`/ai/review/content`）
- **AI 摘要**（`/ai/summary/`，视频摘要）
- AI 配置与用量管理（前端 adminAi.ts）

### 11. AI 数据处理与画像（search-service + ai-service）
- 用户画像记录（`/profile/record/`）
- B 站代理（bili-proxy-service）：链接解析（`/api/v1/bili/resolve/`）、流代理（`/api/v1/bili/stream/`），对接真实 B 站内容源

### 12. 审核与内容安全（core：moderation）
- 内容审核后台（`/moderation/admin/comments|danmaku|prohibited-words|report`）
- 违禁词库：CRUD + **批量导入**（`/moderation/admin/prohibited-words/batch-import`）
- 审核状态机（`content_reviews`）、举报（`/report/submit`）、评论/弹幕审核（`moderation_admin`）

### 13. 平台统计与运营（core）
- 平台统计（`/statistics/`）
- **定时任务系统**（`scheduled_tasks` 表 + 后台 `/admin/scheduled-tasks`：列表、启用 toggle、手动 trigger）
- **运营任务**（`operation_tasks` + `/admin/operation-tasks`）
- 安全设置（`/admin/security-settings`）、**存储迁移**（`/admin/storage/migrate`：本地/MinIO 迁移）
- 转码配置管理（`/admin/transcode-config`，`transcode_config` 表）

### 14. 客服工单系统（support）
- 用户工单（`support_tickets`）
- 客服会话（`/operation/message/tickets/customer-session`、`/operation/tickets/session/`）
- 工单后台管理（`/support/admin/tickets`、`/operation/tickets`）

### 15. 管理后台（`/admin/`，Vue3 + Element Plus，`web/admin/app/views/admin/`）
- **登录与权限**：管理员登录（LoginView）、角色管理（RolesView、`roles`/`permissions`/`role_permissions`/`admin_user_roles` 表）、管理员列表（AdminsView）、无权限页；权限用 `/admin/permissions`
- **核心业务管理**：
  - 视频稿件管理（ManuscriptsView）＋稿件后台端点（`/manuscript/admin/all|pending|processing|statistics`）
  - 分类管理（CategoriesView）
  - 用户管理（UsersView、`/user/admin/list`、用户后台端点）
  - 评论面板（CommentPanel）＋评论管理（`/admin/comments`）
  - 弹幕面板（DanmakuPanel）＋弹幕审核
  - 视频管理（VideoProcessView，视频处理队列）
- **运营配置**：
  - 轮播 Banner 管理（BannerImagesView）
  - 首页管理（IndexManagerView）
  - 推荐位配置（RecommendConfigView）
  - 搜索索引/热搜管理（search admin）
- **内容审核**：内容审核（ContentReviewView）、违禁词管理（ProhibitedWordsView）、举报中心
- **直播管理**：直播间管理（LiveRoomsView）
- **AI 能力**：AI 技能配置（AiSkillsView）、AI 用量统计（AiUsageView）、AI 对话面板（AdminAiChatPanel / 悬浮按钮）
- **字幕管理**：字幕管理（SubtitleManagementView）
- **系统**：系统通知（SystemNotificationManagerView）、操作审计日志（AuditLogsView，`audit_logs` 按月分区）、API 管理（ApiManagementView，`api_configs`/`ai_api_configs`）、登录日志（LoginLogsView）、安全设置
- **任务/Pipeline**：视频处理（VideoProcessView）、转码配置（TranscodeConfigView）、定时任务（ScheduledTasksView）、运营任务（OperationTasksView）
- **客服**：在线客服会话（CustomerChatView）、工单（SupportTicketsView）
- **数据看板**：DashboardView

### 16. 数据中心（web datacenter 组件）
- 数据概览卡（DataCards）
- 数据总览面板（DataOverviewPanel）
- **账号诊断**（AccountDiagnosisPanel）
- **粉丝分析**（FanAnalysisPanel）
- **稿件分析**（ManuscriptAnalysisPanel）
- 趋势图（TrendChart）

### 17. 创作中心（`/platform`）
- 侧边导航（CenterSidebar）＋头部"成为创作者第 X 天"徽章
- 首页仪表盘（CenterDashboard）
- 稿件管理（ManuscriptManager）＋**稿件编辑弹窗**（ManuscriptEditDialog）
- 投稿（UploadView，分块上传）
- 草稿箱（DraftsBox）
- 数据中心（DataCenterView）
- 粉丝管理（FansManager）
- 收藏夹管理（CollectionManager / CreateDialog / AddVideoDialog / Detail / List）

### 18. 用户空间（个人主页，`/space/{uid}`、`/personal-center`）
- 主页 Tab（ProfileHeader + ProfileSidebar + Tab* 全家）
- 投稿列表（Submission）、视频列表（VideoList）
- 收藏（Favorite）/ 收藏夹（CollectionGrid / Detail / EditDialog / AddVideoDialog / FavoriteFolder*）
- 关注/粉丝（FollowList / Fans）、动态（DynamicList）
- 空间搜索（TabSearch）、设置（TabSettings）、兴趣（InterestsPanel）
- 创作中心入口、个人中心（home / info / avatar / login-logs）

### 19. 搜索/社交前端组件
- 搜索页（SearchView + SearchResults：视频/用户/分区筛选）、热搜
- 动态页（DynamicView + 详情 DynamicDetailView）

### 20. 多端（移动）
- **H5 (wap，`/wap/*` 路由)**：首页、频道（channel）、视频播放（横屏）+ **竖屏视频流**（vertical）、直播（areas/list/room）、搜索、热搜、排行、动态、空间（投稿/收藏/粉丝/历史/草稿/资料编辑）、消息（私信 chat/通知 notify）、创作中心、登录
- **Flutter App**（已废弃，移入 `experimental/mobile-flutter`）：auth / home / search / live / video / dynamic / follow / message / creator / profile / upload 模块
- **NativeScript**（已废弃，移入 `experimental/mobile-ns`）：跨端备选
- **Android WebView**：H5 原生壳

### 21. 平台能力
- 微服务 + gRPC（`proto/` 定义，服务间 gRPC 客户端：`clients/ai_client`、`msg_danmaku_client`、`search_client`、`profile_recorder`）
- NATS JetStream 流水线：转码/抽音/字幕/AI 摘要/进度主题，事件发布（`events/event_publisher.go`）
- SSE 实时推送（弹幕/通知/处理进度）、WebSocket（直播间）
- Traefik 网关：限流、压缩、安全头、静态资源永久缓存、按 path 路由（含 live 反向代理、bili 反向代理、`/uploads/` 本地/MinIO 双后端）
- 多副本高可用：业务、PostgreSQL、Redis、NATS 全部主从/集群冗余
- 数据备份 / 恢复（`deploy/db/` 全量备份 + `README` 说明）
- 数据库 73 张表：用户/稿件/视频/评论/弹幕/动态/直播(rooms+seats+linkmic)/收藏/关注/私信/通知/审核/举报/违禁词/热搜/上传会话/订阅/分享/客服工单/操作任务/定时任务/审计日志/登录日志/AI(会话/消息/技能/配置/用量/Api)/画像/交互/专栏/短视频 tags 等，多表按月分区

### 22. 专栏（图文，core + web）
- 后端 `services/core/internal/article`（`/api/v1/article/*`）：草稿箱、我的稿件、`feed` 信息流、按用户查询、保存/发布/软删、浏览量
- 详情权限：未发布/私密专栏仅作者可见
- 互动：点赞、收藏（写入 `favorite_folders`，`article.favorite_count` 同步）、投币（每篇每人上限 2）、分享
- 评论：一级评论 + 回复、评论点赞、作者可关闭评论、评论中 `@昵称` 自动写站内信（`messages.type=3`）
- 前端：阅读页 `/read/cv{id}`、专栏信息流 `/read/home`、动态专栏页 `/opus/{id}`、创作中心 `/platform/upload/text`（TipTap 编辑器）、空间专栏 Tab
- 迁移：`sql/041~043`（articles / article_comments / article_comment_likes / article_coins / favorite_folder_articles）
- 单测：`services/core/internal/article/article_handler_test.go`（覆盖 83%+）

### 23. 应用层 WAF 与 IP 信誉（`shared/pkg/auth`）

在 `IdentityMiddleware` 中、IP 黑名单之后、凭证校验之前执行。只检测/记录/拒绝，不改写请求。

| 环境变量 | 默认值 | 说明 |
|---|---|---|
| `WAF_ENABLED` | `true` | 总开关；`false` 完全跳过检查 |
| `WAF_MODE` | `block` | `block` 命中返回 403；`detect` 只记日志、不拒绝、不扣分（灰度用） |
| `WAF_BYPASS_PREFIXES` | 空 | 逗号分隔的附加白名单路径前缀，追加到内置白名单 |

- **规则清单**：SQLi（`' OR 1=1`、`UNION SELECT`、`--`、`sleep/benchmark`、`; DROP/DELETE/...`）、XSS（`<script`、`javascript:`、`onerror=`、`onload=`、`iframe`）、路径遍历（`../`、`%2e%2e` 等编码）、扫描器 UA（sqlmap/nikto/masscan/nmap 等）、URL >4096、单 header >8192 / 总 header >32KB。
- **严格检查范围**：SQLi/XSS 只查 query string 与 JSON body（前 64KB，原样恢复 body 给下游），且仅对登录/注册/`/api/v1/admin/`/`/api/v1/search/`/`/api/v1/recommend/`/`/api/v1/auth/` 生效；其他端点不做载荷关键词检查。
- **误报白名单**（整体跳过，含传输层规则）：`/api/v1/comment/`、`/api/v1/dynamic/comment/`、`/api/v1/article/comment/`、`/api/v1/article/save`、`/api/v1/danmaku/`，以及通配 `/api/v1/manuscript/{id}/comment`。理由：这些都是用户内容提交端点，已有内容审核与转义流程，关键词规则只会误杀正常创作。
- **响应包络**：命中返回 `403 {"code":403,"message":"request rejected by WAF","data":null}`（detect 模式放行）。
- **IP 信誉**：初始 100；WAF 命中 -20、登录失败 -10；空闲每满 1 小时 +5 回到 100；≤40 自动调用 `IPBlockStore.Block(reason="reputation")` 封禁 1 小时，用一次性标记避免重复写，分数回升后标记清除。信誉存储异常时 `Score` 返回 100 且调用方放行（fail-open，与硬黑名单的 fail-closed 相反）。Redis 不可达时自动降级为进程内实现，`SetupStoresFromEnv` 已同时注册该 store。
- **单测**：`shared/pkg/auth/waf_test.go`（攻击载荷/正常内容不误报/detect/白名单/body 恢复）、`shared/pkg/auth/ip_reputation_test.go`（扣分/升级封禁/一次性/衰减/错误放行/Redis TTL）。

## 快速访问（本地 / 生产 k3s）

本地：`http://localhost/`、`/admin/`、`/wap/`（见「本地开发」）。

生产 k3s：

```
用户端：    http://192.168.31.182/
管理后台：  http://192.168.31.182/admin/
SWAGGER/探活：  GET /api/v1/health
```

## CI/CD

### 流水线总览（GitHub Actions，`.github/workflows/ci.yml`）

`push` 到 `main` 自动触发（也可 `workflow_dispatch` 手动指定服务），产物全部推送到 **GHCR**
（`ghcr.io/chentianxiong123/mybilibili/<service>`，slash 路径）。

```
push main ──► test(门禁脚本 + golangci-lint + 逐模块单测) ──► build-backend(8 服务镜像) ──► GHCR
                           │
                           └───────────────► build-frontend(web/admin 镜像) ──► GHCR
```

| Job | 内容 | 说明 |
|---|---|---|
| **test** | `scripts/arch-gate.sh` / `resp-gate.sh` / `config-gate.sh` / `security-gate.sh` + golangci-lint（逐 module）+ `scripts/test.sh backend-cov` | 门禁失败则不构建镜像（CI 不跑 `go vet`） |
| **frontend-test** | `scripts/test.sh frontend`（vitest） | web/user + web/admin |
| **integration-test / contract-test** | `scripts/test.sh integration` / `contract` | 起 compose 后跑 |
| **build-backend** | 8 个后端服务镜像 | core / search / msg-danmaku / live / ai / studio / work / bili |
| **build-frontend** | 2 个前端应用镜像 | web（:3200）/ admin（:3100） |

### 镜像与版本策略

- **镜像仓库**：`ghcr.io/chentianxiong123/mybilibili/{core,search,msg-danmaku,live,ai,studio,work,bili,web,admin}`
  （CI 的 `IMAGE_PREFIX=<prefix>/mybilibili` + `/<name>`，不是 `mybilibili-<name>`）
- **tag 策略（分场景）**：
  - `:latest` —— 仅开发机 compose / 追溯用，不作为生产引用
  - `:$git-sha` —— CI 随构建推送，生产用它锁定版本；回滚就是改回旧 sha
  - **生产部署：`overlays/prod/kustomization.yaml` 的 `images[].newTag` 锁 git-sha**（overlay 的仓库名必须带 slash 才能匹配 base manifest，否则 newTag 空转）
  - 基础设施镜像（PG/MinIO/NATS/Redis/SRS）在 `base/kustomization.yaml` 用不可变 `digest` 锁定，避免 `latest` + `IfNotPresent` 缓存漂移
- **发布流程**：push main → CI 构建并推 `latest`+`git-sha` → 更新 overlay `newTag` → `kubectl apply -k deploy/k3s/overlays/prod` 滚动更新
- **构建缓存**：`type=gha` 层缓存（`cache-from/cache-to`），增量构建提速
- **多阶段构建**：根目录 `Dockerfile` 按 `SERVICE` build-arg + `target` 选服务，复用公共 base
- **节点绑定**：k3s 两节点拓扑约束——数据层主从按 nodeSelector 钉死节点，业务双副本用 topologySpreadConstraints 强制分散（fnos+laptop 各一）

### 边界说明

- **transcoder 不打镜像**：裸跑宿主机使用系统 FFmpeg（无容器），故不在矩阵中
- **wap 不打镜像**：将打包为移动 App
- 构建仅覆盖 `services/`、`shared/`、`web/`、根 `Dockerfile` 与 CI 自身变更（`paths` 过滤，减少无效构建）
- 部署侧：CI 推镜像后更新 kustomization digest → `kubectl apply -k`（fnos），业务多副本滚动更新

## 文档

`docs/` 记录了关键架构决策与实战踩坑：CSR→SSR 演进、首屏体积优化、SSR 取舍、构建部署优化、移动端三技术栈对比、企业级性能优化方法论等，详见各 `0X-*.md`。

### 历史版本

- **[Java 版本演进历史](./docs/Java版本-SpringCloud微服务历史.md)**：单体版（Spring Boot 2.7）→ 全量微服务（Spring Cloud + Nacos + RocketMQ）→ 聚合微服务（Spring Boot 3.2）。含全业务域、AI（Whisper 字幕 + DeepSeek 摘要/客服/审核）、直播全栈（SRS + WebRTC 视频会议 + 直播桌面 App + OBS 插件）、前端三端。代码保留在 `experimental/old-java-arch/`。