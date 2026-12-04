# 后端共享开发镜像。源码由 dev/docker-compose.yml 挂载，SERVICE 在运行时选择。
# docker compose -f dev/docker-compose.yml build core  # 只构建一次
ARG GO_IMAGE=golang:1.26-bookworm
FROM ${GO_IMAGE} AS devbase
ENV CGO_ENABLED=0 GOOS=linux GOFLAGS=-mod=mod GOWORK=off
ENV GOPROXY=https://goproxy.cn,direct
ENV GOSUMDB=off
# 与现有开发镜像、CI 保持同一套工具版本。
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

FROM devbase AS dev
WORKDIR /app
COPY --chmod=755 entrypoint-dev.sh /usr/local/bin/entrypoint-dev.sh
CMD ["/usr/local/bin/entrypoint-dev.sh"]
