# 日志检索与链路追踪栈（独立 apply）

本目录与 `deploy/k3s/monitoring`（Prometheus）平行，**不并入 overlays/prod**，由运维按顺序单独 apply：

```bash
# 1) 先建可观测性后端与采集器（本目录可独立执行，内含 mybilibili Namespace）
kubectl apply -k deploy/k3s/observability
# 2) 再部署业务（prod.env 里的 OTLP 地址指向 tempo Service）
kubectl apply -k deploy/k3s/overlays/prod
```

> 顺序很重要：`prod.env` 开启 tracing 后业务会把 span 发往 `tempo:4317`；
> 若 Tempo Service 尚未创建，OTLP exporter 会持续重连（不会阻断服务启动，但 trace 会缺失）。

## 组件与数据流

| 组件 | 镜像 | 作用 | 存储 |
|---|---|---|---|
| Loki | `grafana/loki:3.5.0` | 日志聚合/检索，单节点 TSDB + filesystem，7d 保留（compactor） | PVC `loki-data` 10Gi |
| Promtail | `grafana/promtail:3.5.0` | DaemonSet，读宿主机 `/var/log/pods` + `/var/lib/docker/containers`，CRI 解析 + zap JSON 解析 | 无状态（positions 在 emptyDir，重启后从当前位置继续） |
| Tempo | `grafana/tempo:2.8.2` | 链路追踪后端，OTLP gRPC 4317 / HTTP 4318，块保留 7d | PVC `tempo-data` 10Gi |

```
Go 服务 (zap JSON → stderr)  ──Promtail──▶ Loki :3100   （日志检索）
Go 服务 (OTLP/gRPC → tempo:4317) ─────────▶ Tempo :3200  （trace 查询）
```

### 方案取舍：直连 Tempo，不引入 OTel Collector

选择 **服务直连 `http://tempo:4317`**，没有部署 OTel Collector：

- 优点：少一个组件、少一份 `memory_limiter`/`batch` 配置、少一跳故障点；3 节点轻量 k3s 上资源占用更低；Go SDK 自带 batcher，OTLP gRPC 直连足够。
- 代价：没有集中式 tail sampling / 属性清洗 / 多后端路由；将来要同时分发到多个 tracing 后端、按租户改写属性或做尾部采样时，再加 Collector（Deployment + Service + ConfigMap，receiver `otlp`、processor `memory_limiter`+`batch`、exporter `otlp`→`tempo:4317`），业务侧只需把 endpoint 改到 `otel-collector:4317`。
- 日志侧不需要 Collector：Promtail 直接推 Loki，避免 span/log 双写路径的额外运维成本。

### 安全与权限

- Promtail 以 `runAsUser: 0` + 仅 `DAC_READ_SEARCH` capability 读取 root 属主的容器日志（不使用 `privileged: true`），rootfs 只读，positions 写 emptyDir。
- Promtail 的 ServiceAccount 通过 ClusterRole 只读 `pods/nodes/services/endpoints`，供 `kubernetes_sd_configs` 发现本节点 Pod。
- Loki/Tempo 只暴露 ClusterIP Service，没有 IngressRoute。
- Tempo 的 OTLP receiver 显式绑定 `0.0.0.0`（2.7+ 默认 localhost），但仅限集群内部访问。

## 日志查询（Loki）

Promtail 提取的 label：`namespace`、`pod`、`container`、`node`、Pod 的 k8s labels（如 `app`），
以及从 zap JSON 提升的 `level`、`service`、`request_id`、`trace_id`、`method`、`path`、`status`。
日志正文（`line`）仍是完整 JSON，可用 `| json` 在查询侧取更多字段。

```logql
# 最近 1 小时某服务的 error 日志
{service="core", level="error"} |= "panic"

# 按 request_id 串起一次请求（X-Request-ID）
{request_id="req-1234567890"}

# 慢请求 / 5xx（status 为 label，path 基数较高，建议配合具体服务）
{service="core", status=~"5.."} | json | cost > 1s

# 按 Pod 检索 + 统计 5xx 速率
{namespace="mybilibili", app="core"} | json | status >= 500 | rate()

# 以 trace_id 关联日志（若日志中带 trace_id 字段）
{trace_id="0123456789abcdef0123456789abcdef"}
```

用 Grafana 查询：添加 Loki 数据源 `http://loki:3100`，Explore 中粘贴上面的 LogQL。
无 Grafana 时可直接调 HTTP API：

```bash
curl -G 'http://loki:3100/loki/api/v1/query_range' \
  --data-urlencode 'query={service="core", level="error"}' \
  --data-urlencode 'start=1690000000000000000' \
  --data-urlencode 'end=1690003600000000000' | jq .
```

## trace 查询（Tempo）

Go 服务通过 `OTEL_EXPORTER_OTLP_ENDPOINT=http://tempo:4317`（`prod.env`）+ `OTEL_EXPORTER_OTLP_INSECURE=true` 导出 span，采样率 `OTEL_SAMPLE_RATE=0.1`（生产 10%）。

- Grafana：添加 Tempo 数据源 `http://tempo:3200`，Explore → **Search** 按 `service.name` / span 名 / 时间范围查；输入 32 位 hex trace ID 可直接查单条 trace。
- 直连 HTTP：`curl 'http://tempo:3200/api/traces/<traceID>'`、`curl 'http://tempo:3200/api/search?tags=service.name%3Dcore'`。
- 从日志跳 trace：Loki 的 `trace_id` label（有值时）可在 Grafana 中配置 trace link 指向 Tempo datasource；`request_id` 可在 Loki 中反查，再结合访问日志的 `trace_id` 关联。

> 注意：当前 `shared/pkg/observability/logger.go` 并不自动把 trace ID 写进日志字段，
> 因此 `trace_id` label 仅在日志 JSON 本身带该字段时才有值；`request_id` 是现成且稳定的关联键。

## 运维注意

- Loki filesystem 存储不支持 HA，PVC 丢失即日志丢失；保留期依赖 compactor 的 `retention_period: 168h`，磁盘满不会自动清理，需自行监控 PVC 水位。
- Promtail 已在上游标记 deprecated（代码并入 Grafana Alloy）；本栈按项目要求仍用 Promtail，后续可平滑迁移到 Alloy（LogQL/pipeline 语义兼容）。
- 修改 ConfigMap 后需重启对应工作负载：`kubectl -n mybilibili rollout restart deploy/loki deploy/tempo` / `kubectl -n mybilibili rollout restart ds/promtail`。
- 验证：`kubectl -n mybilibili get pods -l 'app in (loki,tempo,promtail)'`，`kubectl -n mybilibili port-forward svc/loki 3100:3100` / `svc/tempo 3200:3200` 后本地访问。
