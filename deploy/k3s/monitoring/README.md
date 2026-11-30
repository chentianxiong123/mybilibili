# deploy/k3s/monitoring/ — 可观测性闭环（采集 → 规则 → 告警 → 面板 → 存储）

本目录由 `overlays/prod/kustomization.yaml` 聚合，随 `kubectl apply -k deploy/k3s/overlays/prod` 一起部署。
本目录之外（base/、overlays/、services/、web/、scripts/）未做改动。

## 组件与数据流

```
业务 Pod (/metrics) ─┐
kube-state-metrics ──┼─> Prometheus (TSDB 5Gi PVC, retention 7d)
postgres-exporter ───┘        │ rule_files: alert-rules.yaml
                              │ alerting.alertmanagers -> alertmanager:9093
                              v
                         Alertmanager ── critical(severity=critical) ─> webhook 接收人
                                      └─ warning (severity=warning)  ─> email 接收人

Grafana (provisioning: datasource -> http://prometheus:9090, dashboard 自动加载)
```

## 新增/修改文件

| 文件 | 作用 |
| --- | --- |
| `prometheus-config.yaml` | 增加 `alerting.alertmanagers` 指向 `alertmanager:9093`；`mybilibili-services` job 增加 `work:8090` |
| `prometheus-deployment.yaml` | TSDB 卷从 emptyDir 改为 PVC `prometheus-data`（保留 `--storage.tsdb.retention.time=7d`） |
| `prometheus-pvc.yaml` | 5Gi PVC，`storageClassName: local-path`（k3s 默认；如集群用别的 SC 请改这里） |
| `work-service.yaml` | 新增 work Service，端口 8090，selector `app: work` 与 `base/backend.yaml` 的 work Deployment 对齐；`/metrics` 在 admin 端口匿名暴露 |
| `alertmanager.yaml` | Alertmanager ConfigMap（route + receiver + inhibit）、Deployment（探针/securityConfig/envsubst initContainer）、Service |
| `grafana.yaml` | Grafana Deployment/Service、DataSource 与 dashboard provider ConfigMap、`/grafana` IngressRoute |
| `grafana-dashboards.yaml` | Dashboard JSON ConfigMap（up / QPS / 错误率 / P99 延迟 / 依赖健康 / DB 连接数） |
| `kustomization.yaml` | 把上述新增资源加入 resources |

## 部署前必须创建的 Secret

Secret 不在 resources 中，`apply -k` 不会覆盖它们（与 base 的凭据策略一致）。

```bash
# Grafana admin 密码（GF_SECURITY_ADMIN_PASSWORD 从此处引用，清单中不写死）
kubectl -n mybilibili create secret generic grafana-secret \
  --from-literal=admin-password='<强密码>'

# Alertmanager 通知渠道：所有 key 都是可选的，缺省会落到占位默认值（不会让 Pod 起不来）。
# 真实推送请按实际值填写；改完需 rollout restart 让 initContainer 重新渲染配置。
kubectl -n mybilibili create secret generic alertmanager-secret \
  --from-literal=webhook-url='https://<your-webhook-endpoint>' \
  --from-literal=smtp-host='smtp.example.com' \
  --from-literal=smtp-port='587' \
  --from-literal=smtp-from='alertmanager@example.com' \
  --from-literal=smtp-user='<smtp-user>' \
  --from-literal=smtp-pass='<smtp-password>' \
  --from-literal=email-to='ops@example.com'
```

| Secret key | 默认值（占位） | 用途 |
| --- | --- | --- |
| `webhook-url` | `https://example.invalid/alertmanager/webhook` | critical 告警与未匹配告警的 webhook 地址 |
| `smtp-host` / `smtp-port` | `smtp.example.invalid` / `587` | SMTP 服务器 |
| `smtp-from` / `smtp-user` / `smtp-pass` | `alertmanager@example.invalid` / 空 / 空 | SMTP 发件人与认证 |
| `email-to` | `ops@example.invalid` | warning 告警收件人 |

渲染机制：`alertmanager-config` ConfigMap 里的 `alertmanager.yml` 是带 `${...}` 占位符的模板，
initContainer（`nginx:1.27-alpine` 自带 `envsubst`）把 Secret 值渲染到 emptyDir 后由 Alertmanager 加载。
因此**改 Secret 后须重启 Pod**：

```bash
kubectl -n mybilibili rollout restart deploy/alertmanager
kubectl -n mybilibili rollout restart deploy/grafana   # 只在改了 grafana-secret 时需要
```

路由规则见 `alertmanager.yaml`：`severity="critical"` → `critical-webhook`；
`severity="warning"` → `warning-email`；未匹配的告警 → `webhook-fallback`。
`inhibit_rules` 会在同一 `alertname`/`instance` 已有 critical 时压制 warning。

## 部署后怎么访问

### Grafana

方式一：通过 Traefik IngressRoute（`https://<站点域名>/grafana`，证书由 letsencrypt 解析器签发）：

```
https://<你的站点域名>/grafana
```

登录用户 `admin`，密码为 `grafana-secret` 的 `admin-password`。
`GF_SERVER_SERVE_FROM_SUB_PATH=true` + `GF_SERVER_ROOT_URL=.../grafana` 已配好，Grafana 会自己处理 `/grafana` 前缀，
不需要 Traefik stripPrefix。

方式二：port-forward（不用改 IngressRoute）：

```bash
kubectl -n mybilibili port-forward svc/grafana 3000:3000
# 浏览器打开 http://localhost:3000/grafana
```

DataSource `Prometheus`（uid `prometheus`）和 Dashboard `MyBiliBili / MyBiliBili 服务总览`
由 provisioning 目录自动加载，无需手工导入。面板包含：

- 服务健康概览：`up`
- QPS：`sum by (instance) (rate(http_requests_total[5m]))`
- 错误率：5xx / 总请求的 5m 速率比
- 延迟：`histogram_quantile(0.99, sum by (le, instance) (rate(http_request_duration_seconds_bucket[5m])))`
- 依赖健康：`health_dependency_status`
- DB 连接：`pg_stat_database_numbackends{datname="mybilibili"}`

### Alertmanager

```bash
kubectl -n mybilibili port-forward svc/alertmanager 9093:9093
# UI: http://localhost:9093
```

## 告警验证

### 1. Prometheus 是否已连上 Alertmanager / 是否抓到 work

```bash
kubectl -n mybilibili port-forward svc/prometheus 9090:9090
curl -s http://localhost:9090/api/v1/alertmanagers   # 应看到 alertmanager:9093，active 不为 0
curl -s 'http://localhost:9090/api/v1/targets?state=active' | grep -o 'work:8090'
curl -s http://localhost:9090/api/v1/rules          # 5 条规则应全部加载
```

### 2. 用 Alertmanager API 发测试告警（不需要 Prometheus 参与）

critical（走 webhook）：

```bash
curl -i -XPOST http://localhost:9093/api/v2/alerts \
  -H 'Content-Type: application/json' \
  -d '[{
    "labels": {"alertname": "SmokeTestAlert", "severity": "critical", "instance": "manual-test"},
    "annotations": {"summary": "Alertmanager 冒烟测试（critical → webhook）"}
  }]'
```

warning（走 email）：

```bash
curl -i -XPOST http://localhost:9093/api/v2/alerts \
  -H 'Content-Type: application/json' \
  -d '[{
    "labels": {"alertname": "SmokeTestAlert", "severity": "warning", "instance": "manual-test"},
    "annotations": {"summary": "Alertmanager 冒烟测试（warning → email）"}
  }]'
```

返回 `200` 表示告警已进入 Alertmanager；再用
`curl -s http://localhost:9093/api/v2/alerts` 查看，或到 webhook/邮箱确认投递。
测试告警默认 5 分钟 `resolve_timeout` 后自动清除；也可手工过期：

```bash
curl -XPOST http://localhost:9093/api/v2/alerts \
  -H 'Content-Type: application/json' \
  -d '[{"labels":{"alertname":"SmokeTestAlert","severity":"critical","instance":"manual-test"},"endsAt":"2020-01-01T00:00:00Z"}]'
```

### 3. 检查渲染出的实际配置

```bash
kubectl -n mybilibili exec deploy/alertmanager -- cat /etc/alertmanager/alertmanager.yml
```

确认 `${...}` 已被替换为真实值；若仍是占位符，说明 Secret key 名不匹配或 Pod 未重启。

## 已知问题（不在本次范围，仅记录）

- `bili-proxy` 同时套了 gin `AccessLog` 与 `AccessLogHTTP` 中间件，同一请求可能被计两次，
  会让 QPS/错误率面板及 `HighHTTPErrorRate` 告警偏高。需要后续在 services 侧统一中间件后修正。
- `base/networkpolicy.yaml` 已放行同 namespace 互访，因此 Prometheus → work:8090、Grafana → Prometheus
  不受影响；Grafana Pod 不在该 NetworkPolicy 的 podSelector 中，Traefik → Grafana 也不受限。

## 本地校验

```bash
/tmp/kbin/kustomize build deploy/k3s/overlays/prod >/dev/null
python3 - <<'PY'
import glob, yaml
for f in sorted(glob.glob('deploy/k3s/monitoring/*.yaml')):
    with open(f, encoding='utf-8') as fh:
        list(yaml.safe_load_all(fh))
    print('OK', f)
PY
```
