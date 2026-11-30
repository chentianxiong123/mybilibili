# 统一多阶段 Dockerfile — 构建上下文为仓库根
#
# 用法:
#   docker build --build-arg SERVICE=core -t mybilibili-core .
#   docker build --build-arg SERVICE=bili-proxy --build-arg CMD_DIR=bili-proxy -t mybilibili-bili .
#
# SERVICE 取值（与 services/ 下目录名一致）:
#   core ai search msg-danmaku live studio work bili-proxy
# CMD_DIR: 服务 cmd 下的子目录名（默认与 SERVICE 相同）。
#   bili-proxy 服务需 --build-arg CMD_DIR=bili-proxy

ARG GO_IMAGE=golang:1.26-bookworm

# ============ 构建阶段 ============
FROM ${GO_IMAGE} AS build
ARG SERVICE
ARG CMD_DIR
ENV CGO_ENABLED=0 GOOS=linux GOFLAGS=-mod=mod GOWORK=off
# 国内网络: Go 模块走七牛代理(主) + 直连(备)，关闭校验加速
ENV GOPROXY=https://goproxy.cn,direct
ENV GOSUMDB=off

WORKDIR /build
# 先拷依赖清单利用缓存
COPY shared/pkg/go.mod shared/pkg/go.sum* ./shared/pkg/
COPY services/${SERVICE}/go.mod services/${SERVICE}/go.sum* ./services/${SERVICE}/
RUN cd services/${SERVICE} && go mod download
# 拷全部源码
COPY shared/pkg ./shared/pkg
COPY services/${SERVICE} ./services/${SERVICE}/
# 编译：CMD_DIR 默认与 SERVICE 相同
RUN DIR="${CMD_DIR:-${SERVICE}}" \
    && cd services/${SERVICE} && go build -o /out/app ./cmd/${DIR}

# ============ 开发基础阶段（8 服务共享，只构建一次） ============
# 工具链 + lint 工具集中在此，8 个服务镜像只叠加各自源码（几 MB）。
# 避免每个服务各装一份 Go 工具链（原 8×1.62GB = 13GB）。
#
# 用法：
#   docker build --target devbase -t mybilibili-devbase .   # 一次
#   docker compose build core                                # 之后各服务秒建
# 容器内可直接跑（与 CI 同版本）：
#   docker compose exec core golangci-lint run ./...
#   docker compose exec core goimports -l .
FROM ${GO_IMAGE} AS devbase
ENV CGO_ENABLED=0 GOOS=linux GOFLAGS=-mod=mod GOWORK=off
ENV GOPROXY=https://goproxy.cn,direct
ENV GOSUMDB=off
# 版本锁定：与 CI（.github/workflows/ci.yml）保持一致，避免本地/CI 结果漂移
ARG AIR_VERSION=v1.52.3
ARG GOLANGCI_LINT_VERSION=v2.15.0
ARG GOIMPORTS_VERSION=v0.53.0
ARG MOCKGEN_VERSION=v0.6.0
ARG GOSEC_VERSION=v2.22.10
RUN go install github.com/air-verse/air@${AIR_VERSION} \
 && go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@${GOLANGCI_LINT_VERSION} \
 && go install golang.org/x/tools/cmd/goimports@${GOIMPORTS_VERSION} \
 && go install go.uber.org/mock/mockgen@${MOCKGEN_VERSION} \
 && go install github.com/securego/gosec/v2/cmd/gosec@${GOSEC_VERSION}

# ============ 开发阶段（热重载） ============
FROM devbase AS dev
ARG SERVICE
ENV SERVICE=${SERVICE}

WORKDIR /app
COPY shared/pkg ./shared/pkg
COPY services/${SERVICE} ./services/${SERVICE}/
COPY entrypoint-dev.sh /usr/local/bin/entrypoint-dev.sh
RUN chmod +x /usr/local/bin/entrypoint-dev.sh

EXPOSE 8080
CMD ["/usr/local/bin/entrypoint-dev.sh"]

# ============ 运行阶段 ============
# 极简基底：Go 服务为 CGO_ENABLED=0 纯静态二进制，Alpine 只需 ca-certificates。
# 不装 ffmpeg/chrome——图片转 WebP 已前移到前端，转码由裸跑 transcoder 承担。
# 镜像体积对比：debian-bookworm-slim(~70MB) → alpine(~3.5MB + certs)。
#
# 启动模型（参考 postgres/redis/nginx 官方镜像）:
#   entrypoint.sh 以 root 身份负责初始化(数据目录 chown 等)，
#   然后 su-exec drop 到非 root 用户 (app) 跑业务二进制。
#   这样既保证安全 (二进制非 root 跑)，又解决 external volume
#   任意所有权导致的写权限问题。
FROM alpine:3.20 AS runtime
RUN apk add --no-cache ca-certificates tzdata su-exec \
    && addgroup -S app && adduser -S -G app app
COPY --from=build /out/app /app
COPY entrypoint.sh /usr/local/bin/entrypoint.sh
ENTRYPOINT ["/usr/local/bin/entrypoint.sh"]
CMD ["/app"]
