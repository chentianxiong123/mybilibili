# 开发与部署镜像整理

本轮基线：56b9d3b3。保留工作区中四入口页面的未提交改动。所有项目构建、工具运行和数据库操作均在本项目 Docker Compose 中执行。

## 已完成

- dev/Dockerfile 独立构建 Debian/glibc 开发工具镜像；八个后端共用 mybilibili-dev:latest，SERVICE 运行时选择。
- 已将实际开发容器切换到共享镜像，并清理原八个逐服务开发镜像标签。后续按用户要求，确认旧 msg-danmaku 已由 messaging 替代且无独立数据卷后，删除该停止状态容器及旧镜像；源码和宿主缓存保留。
- Air 只监听本服务与 shared/pkg，包含 Go 模块清单；配置在容器 /tmp 生成，不改写仓库中的 .air 文件。
- 根 Dockerfile 仅负责正式镜像，构建与运行基底均为 Alpine/musl，Go 仍采用 CGO_ENABLED=0 静态编译。
- deploy/compose 提供单机正式部署、独立数据卷和可选本机构建覆盖文件，复用现有 K3s 的逐服务 GHCR 镜像路径。
- K3s 既有清单与版本锁定保留，仅更新说明。两种部署通过同一 git-sha 选择同一版本正式镜像。
- dev-image 工作流独立发布共享开发镜像；修复现有正式 CI 的 jobs 缩进和前端构建上下文。
- 浏览器验收修复正式后台 Nginx 的 /admin/ 文件映射，避免 JavaScript 返回 HTML 导致白屏。

## 验证

| 项目 | 结果 | 证据 |
|------|------|------|
| 开发 Compose 配置与构建定义 | PASS | 八服务展开后镜像名与 build 定义均只有一种；SERVICE 均显式配置 |
| 开发镜像单独构建、八服务批量构建 | PASS | docker compose -f dev/docker-compose.yml build core，以及八服务 build |
| 开发八服务健康接口 | PASS | core/search/messaging/live/ai/studio/work/bili 均返回 200 |
| Air 监听范围 | PASS | 等内容改写 search/go.mod 仅 search 重编译；改写 shared/pkg/go.mod 八服务各重编译一次 |
| 正式镜像 | PASS | 八个后端、web、admin 全部通过实际 Docker 构建；运行容器确认 Alpine/musl |
| 单机正式部署 | PASS | 独立项目 mybilibili-image-audit，16 容器启动；14 个有健康检查的容器 healthy，其余两个 running |
| 新库初始化 | PASS | 完整执行至 050；portal_entries、user_events、user_2fa 等表存在 |
| 正式主站与后台 | PASS | 主站打开；后台脚本 MIME 正确、缺失资源 404；临时管理员登录并打开频道内容管理，浏览器无报错 |
| K3s 配置 | PASS | Kustomize v5.6.0 渲染 100 个资源；10 个应用镜像保留既有 git-sha |
| 工作流与差异 | PASS | 两份工作流 YAML 可解析，正式工作流 6 个 job、开发工作流 1 个 job；git diff --check |
| 远端 Actions / K3s 集群应用 | NOT_RUN | 没有推送、发布或应用集群资源 |

## 验收中处理的旧状态

- 开发 NATS 中四个现有持久消费者 MaxDeliver=-1，与当前源码 MaxDeliver(3) 冲突，导致 work 启动失败。仅在待处理和待确认消息均为 0 时更新 MaxDeliver 为 3；更新前后 delivered/ack_floor 均不变。未删除流、消费者或消息；调整前完整记录在桌面验收目录。
- 三份旧迁移 046/047/048 在本机为 600，容器 postgres 用户无法读取。已调整读取权限，并在部署说明加入 chmod a+r sql/*.sql。此前中断的临时验收库已删除并重新完整初始化，没有重置开发数据库。
- 全新 MinIO 不包含历史演示数据引用的媒体文件，主站取样可见相应图片 403；没有从开发环境复制媒体。正式迁移须恢复对象存储备份。
- 历史 SQL 中的演示管理员不能用登录页提示的 admin/admin123 登录；浏览器验收使用仅在临时数据库创建的独立账号，没有更改开发管理员或密码。

详细日志、截图和验收说明：/home/a1/桌面/mybilibili/镜像整理-2026-12-04/。

临时部署栈、六个临时数据卷和十个临时应用镜像标签均已清理；开发环境保持运行，清理后再次核验八个后端健康接口均返回 200。本地验收未发布远端镜像或应用 K3s。现有远端 contract-test 仍依赖开发 Compose 的外部网络、卷和未跟踪的 dev/.env；本轮未执行干净 runner 的完整 Actions 流程，不能将本地构建通过视为远端全流程通过。
