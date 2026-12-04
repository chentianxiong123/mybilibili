# 单机微服务部署

八个后端继续分别运行，主站、管理后台、PostgreSQL、Redis、MinIO、NATS、SRS 和 Traefik 由 Compose 管理。应用使用与 K3s 相同的 GHCR 镜像路径和版本标签；没有源码挂载、Air 或开发缓存。

后端正式镜像在根 Dockerfile 中构建：构建基底与运行基底均为 Alpine/musl。Go 服务保持 CGO_ENABLED=0 静态编译，不额外引入 libc 的动态链接依赖。开发镜像单独位于 dev/Dockerfile。

## 配置与启动

以下命令均从仓库根执行：

~~~sh
cp deploy/compose/.env.example deploy/compose/.env
# 编辑 .env，填写密码、JWT 密钥、站点根域和已发布的 IMAGE_TAG
# SQL 是只读挂载，容器内 postgres 用户需要有读取权限
chmod a+r sql/*.sql
docker compose --env-file deploy/compose/.env -f deploy/compose/docker-compose.yml config --quiet
docker compose --env-file deploy/compose/.env -f deploy/compose/docker-compose.yml pull
docker compose --env-file deploy/compose/.env -f deploy/compose/docker-compose.yml up -d --wait
~~~

.env.example 中的 IMAGE_TAG 沿用本轮开始时 K3s 锁定的 git-sha，不代表最新版本。部署本轮源码必须先发布对应镜像，再填写其 git-sha。Compose 不自动修改 K3s 的版本锁；同版本部署时，两边显式选择同一 git-sha。

POSTGRES_PASSWORD、JWT_SECRET、MINIO_ROOT_USER、MINIO_ROOT_PASSWORD 不提供默认值。PG 密码通过 DSN 传递，建议使用随机十六进制串；JWT 密钥应使用足够长的随机值。MinIO 根账号和业务访问凭据在此单机方案中使用同一组配置。

SITE_ROOT_DOMAIN 是站点共同根域；www、space、live、music 等使用它的子域名。修改根域时同步更新 ALLOWED_ORIGINS。默认 HTTP 配置用于本机验收；由外部网关提供 HTTPS 时将 COOKIE_SECURE 改为 true。端口从 HTTP_PORT 等变量读取，默认 HTTP_PORT=80；同机已有开发环境时使用不同端口。

SRS 沿用 deploy/srs/srs.conf。部署直播前须将该文件的 rtc_server.candidate 改为浏览器能访问的部署机地址。转码服务仍是现有外置架构，TRANSCODER_ADDR 可设置实际节点地址；work 初始转码池为空，节点管理记录写入独立 work-data 卷。

## 本机构建正式镜像

默认入口只拉取正式镜像。需要从当前源码构建时附加 build.yml，并将 IMAGE_TAG 设置为这次构建的版本：

~~~sh
docker compose --env-file deploy/compose/.env -f deploy/compose/docker-compose.yml -f deploy/compose/build.yml build
docker compose --env-file deploy/compose/.env -f deploy/compose/docker-compose.yml up -d --no-build --wait
~~~

也可在 build 后指定服务名，只构建该服务。前端构建上下文同样为仓库根，保持与现有 Dockerfile 的 COPY 路径一致。

## 数据与升级

默认项目名是 mybilibili-prod，网络和数据卷由此项目单独创建，不复用开发机的 external 卷，也不自动接管 K3s 的 PVC。可以用 -p 指定独立部署项目。Traefik 只读取本项目的标签，避免与开发环境串路由。

全新 PostgreSQL 数据卷使用 sql/ 中的现有初始化脚本。已有数据库不会重跑 docker-entrypoint-initdb.d，升级时须按版本审核并执行所需迁移，再更新应用镜像。切换编排方式前需要单独迁移数据库和对象存储；更改 Compose 文件本身不会复制数据。

初始化脚本含历史演示记录，全新 MinIO 卷不包含这些记录引用的媒体文件；实际部署需要导入对应对象存储备份，或者在后台整理演示内容。

数据库、Redis、MinIO、NATS 提供就绪检查，后端等待基础设施健康，前端等待对应后端健康。PostgreSQL 使用 TCP 检查，避免初始化临时实例提前放行。NATS 使用包含 wget 的 Alpine 变体验证 JetStream 就绪。

升级和回滚均通过 .env 的 IMAGE_TAG 选择已发布版本，再执行 up -d --wait。回滚应用不会自动回滚数据库迁移。
