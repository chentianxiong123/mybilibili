# 单机开发

本目录负责开发环境：源码挂载、Air 热更新、工具链和构建缓存。正式部署入口见 deploy/compose/ 与 deploy/k3s/。

八个 Go 服务共用一个 Debian/glibc 开发镜像 mybilibili-dev:latest。镜像中没有项目源码，SERVICE 由各容器的运行环境指定；work 也显式设置 SERVICE=work。前端继续使用原有 Bun 镜像。

从仓库根执行：

~~~sh
# 只构建一次共享开发镜像
docker compose -f dev/docker-compose.yml build core

# 启动全部服务，或指定需要的服务
docker compose -f dev/docker-compose.yml up -d --no-build
docker compose -f dev/docker-compose.yml up -d --no-build search

# Go 测试始终在本项目容器内执行
docker compose -f dev/docker-compose.yml exec -T core sh -c 'cd /app/services/core && go test ./...'
~~~

也可以沿用 up -d --build；八个后端的构建定义和镜像名完全相同，不再传入逐服务的构建参数。修改业务源码只需等待 Air，不需要重建镜像。工具链或 entrypoint-dev.sh 改动后，重新 build core，再 up -d --no-build。

Air 在容器内 /tmp/mybilibili-air/ 生成配置，只监听当前 services/<SERVICE> 和 shared/pkg，包含 go.mod/go.sum。配置不再写回源码目录。其他服务或前端的修改不会触发本服务重编译，共享 Go 代码修改会触发各相关容器重编译。

保留现有的宿主缓存挂载、mylib 网络、external 数据卷和 mybilibili-* 容器名。共享缓存不代表在宿主机启动开发进程。此配置依赖开发机已有的网络、数据卷及 dev/.env，不承担新机器的正式部署初始化。

开发镜像与正式镜像使用不同 Dockerfile。根 Dockerfile 只构建正式运行镜像；开发工具通过独立的 dev-image CI 发布，正式 CI 不打包 Air、lint 等工具。
