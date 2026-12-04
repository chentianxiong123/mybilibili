# deploy/k3s/ — 部署机（fnos）K3s 部署清单

> **本目录只用于部署机（fnos，192.168.31.225）**。开发机用 `dev/docker-compose.yml`。
> 开发入口是 dev/docker-compose.yml；单机正式部署另见 deploy/compose/。
> K3s 与单机部署共用根 Dockerfile 和同一套逐服务 GHCR 运行镜像；配置分别维护。

## 结构（以实际仓库为准）

```
k3s/
├── traefik/
│   ├── kustomization.yaml        # 独立 kustomization（不设 namespace，保留 kube-system）
│   └── traefik.yaml              # Traefik CRD + RBAC + Deployment + Service
└── base/
    ├── kustomization.yaml        # 资源编排入口（含 configMapGenerator + 基建镜像 digest）
    ├── namespace.yaml            # mybilibili 命名空间
    ├── infra.yaml                # PostgreSQL 主从 / Redis 主从 / MinIO / NATS
    ├── config/
    │   ├── common.env            #   两机一致：gRPC 地址 / 目录 / 日志 / MQ 类型
    │   └── prod.env              #   部署机差异：Service 名 + 安全/CORS/OTEL/LLM
    ├── secret.example.yaml       # ★ 凭据清单说明（模板，不在 resources，禁止 apply）
    ├── work-config.yaml          # work 转码池配置（ConfigMap）
    ├── networkpolicy.yaml        # 业务 Pod 基础网络隔离
    ├── backend.yaml              # 8 个后端 Deployment
    ├── frontend.yaml             # web(Nuxt SSR) + admin(SPA) Deployment/Service
    ├── pvc.yaml / service.yaml / ingress.yaml / pdb.yaml / srs.yaml
    └── pg-entrypoint.yaml        # PG 主从初始化 ConfigMap
└── overlays/
    └── prod/
        └── kustomization.yaml    # prod overlay：聚合 base + traefik，锁业务镜像 git-sha
```

**注意**：
- `base/` 包含全部基础设施；traefik 及其 CRD 由 `overlays/prod` 一起聚合进 `apply -k`。
  Traefik 单独放目录是因为 base 的 `namespace: mybilibili` 会把 `kube-system` 下的
  SA/Service/Deployment 一起改写，导致 RBAC subject 错位。
- 非敏感配置由 `configMapGenerator` 从 `config/common.env + config/prod.env` 生成
  `mybilibili-config`，改配置后重新 `apply -k` 即滚动更新。
- 开发机 compose 的差异配置在 `dev/_env/dev.env`，**不存在** `base/config/dev.env`。

## 前置步骤：创建 Secret（必须，且只需一次）

仓库不再提交任何可猜测的默认口令，`kubectl apply -k` 也**不会创建或覆盖**这些 Secret。
在 fnos 上按顺序执行（密码用 `openssl rand -hex 32` 之类生成）：

```bash
kubectl apply -f deploy/k3s/base/namespace.yaml

# 1. 业务凭据（JWT / PG DSN / MinIO / AI LLM）
kubectl -n mybilibili create secret generic mybilibili-secret \
  --from-literal=JWT_SECRET='<随机串>' \
  --from-literal=PG_DSN='postgres://postgres:<与 infra-secret 相同密码>@postgres:5432/mybilibili?sslmode=disable' \
  --from-literal=MINIO_ACCESS_KEY='<与 infra-secret MINIO_ROOT_USER 相同>' \
  --from-literal=MINIO_SECRET_KEY='<与 infra-secret MINIO_ROOT_PASSWORD 相同>' \
  --from-literal=AI_LLM_API_KEY='<OpenAI 兼容端点 API Key>'

# 1b. 双因素认证（TOTP）加密密钥 —— 可选，不设置则 2FA 功能关闭（fail-closed）
# 必须 32 字节 hex（64 个十六进制字符）；生成：openssl rand -hex 32
# core Deployment 已 envFrom mybilibili-secret，因此把 key 追加进同一个 secret 即生效：
# kubectl -n mybilibili create secret generic mybilibili-secret ... \
#   --from-literal=TWOFA_ENCRYPTION_KEY="$(openssl rand -hex 32)"

# 2. 基础设施凭据（Postgres / MinIO）
kubectl -n mybilibili create secret generic infra-secret \
  --from-literal=POSTGRES_PASSWORD='<强密码>' \
  --from-literal=MINIO_ROOT_USER='<管理员账号>' \
  --from-literal=MINIO_ROOT_PASSWORD='<强密码>'

# 3. PG 流复制凭据
kubectl -n mybilibili create secret generic pg-repl-secret \
  --from-literal=user='repluser' --from-literal=password='<强密码>'

# 4. GHCR 私有镜像拉取凭据（所有 Deployment 的 imagePullSecrets 引用）
kubectl -n mybilibili create secret docker-registry ghcr-secret \
  --docker-server=ghcr.io --docker-username='<github-user>' \
  --docker-password='<PAT: read:packages>'
```

完整 key 清单见 `base/secret.example.yaml`。改口令只需 `kubectl -n mybilibili create secret ... --dry-run=client -o yaml | kubectl apply -f -`，
不会触碰已存在的其他 Secret。

**部署前还必须改**：`base/config/prod.env` 的 `ALLOWED_ORIGINS=REPLACE_ME_WITH_PUBLIC_ORIGIN`
换成真实站点 origin（逗号分隔），否则浏览器跨域会被拒绝；有 OTLP Collector 时再填
`OTEL_EXPORTER_OTLP_ENDPOINT`（留空表示关闭链路追踪，不影响启动）。

## 部署（在部署机 fnos 上执行）

```bash
kubectl apply -k deploy/k3s/overlays/prod
```

`overlays/prod` 已包含 Traefik 的 CRD 与 IngressRoute；kubectl 会先应用 CRD。
若集群的 kubectl 版本较旧、报 `no matches for kind "IngressRoute"`，先手工执行一次
`kubectl apply -f deploy/k3s/traefik/traefik.yaml`，再重新 apply -k。

## 镜像与升级

- 后端根 Dockerfile 的正式构建和运行基底均为 Alpine/musl，Go 服务保持纯 Go 静态编译。
  开发工具镜像已拆到 dev/Dockerfile，由独立 dev-image 工作流构建，不进入本目录部署。

- CI（`.github/workflows/ci.yml`）push main 自动构建推 GHCR，仓库路径为
  `ghcr.io/chentianxiong123/mybilibili/{core,search,messaging,live,ai,studio,work,bili,web,admin}`
  （**slash** 路径，不是 `mybilibili-core` 这种 hyphen 名），同时推 `latest` 和 `git-sha`。
- 业务镜像：`overlays/prod/kustomization.yaml` 的 `images[].newTag` 锁 git-sha。
  **升级**：改 `newTag` 为新 git-sha → `kubectl apply -k deploy/k3s/overlays/prod`；**回滚**同理改回旧值。
- 基础设施镜像（PG/MinIO/NATS/Redis/SRS）：`base/kustomization.yaml` 的 `images[].digest`
  用不可变 digest 锁定（这些镜像只有可变 tag，`latest + IfNotPresent` 会缓存旧层）。
- **改配置**：编辑 `base/config/common.env` 或 `base/config/prod.env` → 重新 apply -k。
- TRANSCODER_ADDR 差异：k3s 用 `base/config/prod.env` 的 `192.168.31.225`；
  compose 用 `dev/_env/dev.env` 的 docker 网关 `172.18.0.1`。

## 已修复的运行期注意事项

- **SSR 上游**：`frontend.yaml` 显式注入 `CORE_HOST/SEARCH_HOST/MSG_HOST/LIVE_HOST`，
  值为 k3s Service 名（代码自行拼 `http://<host>:<port>`，不要写 scheme/port）。
- **探针**：所有业务容器加 `startupProbe`（约 150s 启动窗口）；work 的 liveness
  改为 TCP 探测真实 admin 端口 8090（旧 `test -d /proc/1` 恒真）。
- **securityContext**：后端镜像 entrypoint 以 root 初始化 PVC 权限后 su-exec 到 app，
  因此只保留 `CHOWN/SETUID/SETGID`，其余 capabilities 全部 drop；前端镜像未声明
  非 root USER，故不强制 `runAsNonRoot`，只 drop capabilities + 禁止提权。
- **NetworkPolicy**：业务 Pod 默认拒绝非白名单流量；同 namespace（含 infra）与 DNS
  放行，外部仅放行 bili/AI LLM/transcoder 所需网段。

## transcoder 裸跑（不在 k3s 内）

transcoder 用系统 ffmpeg + 显卡驱动，按 GPU 类型编译：
```bash
# AMD/Intel (VAAPI)
make build-transcoder-vaapi    # → /tmp/mybilibili-transcoder-vaapi

# NVIDIA (NVENC)
make build-transcoder-nvenc    # → /tmp/mybilibili-transcoder-nvenc

# 软编（无 GPU）
make build-transcoder-soft     # → /tmp/mybilibili-transcoder
```
哪台机器把对应版本放到 `/tmp/mybilibili-transcoder` 启动即可。work 的转码节点列表
来自 `base/work-config.yaml`（初始 `nodes: []`），可通过 work admin API 在运行时注册。
