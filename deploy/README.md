# 开发与部署入口

| 场景 | 配置入口 | 后端镜像 |
|------|----------|----------|
| 单机开发 | dev/docker-compose.yml | dev/Dockerfile，共享 mybilibili-dev:latest，Debian/glibc，源码挂载与 Air |
| 单机微服务部署 | deploy/compose/docker-compose.yml | 根 Dockerfile，逐服务正式镜像，Alpine/musl 基底 |
| K3s 部署 | deploy/k3s/overlays/prod | 与单机部署复用同一套逐服务正式镜像 |

开发容器保留原有服务划分。共享一个开发镜像不合并进程或容器。正式部署不打包开发工具，也不挂载源码。

## 单机开发

~~~sh
docker compose -f dev/docker-compose.yml build core
docker compose -f dev/docker-compose.yml up -d --no-build
~~~

缓存、现有数据卷和热更新说明见 dev/README.md。

## 单机正式部署

~~~sh
cp deploy/compose/.env.example deploy/compose/.env
# 填写凭据、站点域名和已发布的 IMAGE_TAG
docker compose --env-file deploy/compose/.env -f deploy/compose/docker-compose.yml up -d --wait
~~~

本机构建正式镜像时附加 deploy/compose/build.yml。数据初始化、升级与端口说明见 deploy/compose/README.md。

## K3s

沿用现有 base/prod overlay、Secret、PVC、探针和镜像版本锁定：

~~~sh
kubectl apply -k deploy/k3s/overlays/prod
~~~

操作前按 deploy/k3s/README.md 配置 Secret 和生产域名。本轮不自动应用集群资源，也不更新现有锁定版本。

## 构建与数据边界

.github/workflows/dev-image.yml 单独发布开发镜像；.github/workflows/ci.yml 发布八个后端和两个前端正式镜像。单机部署 IMAGE_TAG 与 K3s images.newTag 选择相同 git-sha 时，运行的是同一版本镜像。

三种环境分别维护自己的地址、凭据和存储。单机正式部署创建独立项目数据卷，不自动复用开发 external 卷或 K3s PVC；迁移数据需要单独执行备份与恢复。更换编排方式不会自动迁移数据库和 MinIO 文件。
