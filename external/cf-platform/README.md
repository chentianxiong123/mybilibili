# cf-platform

Cloudflare 平台件配置记录（非 Worker）。

## AI Gateway
- 网关 id：main（2026-12-31 用 global key API 创建）
- 配置：缓存 TTL 3600s、日志开启、限流 100/60s sliding
- 用法：Workers AI 绑定加 gateway: { id: "main" }，或 REST 请求走
  https://gateway.ai.cloudflare.com/v1/{account_id}/main/workers-ai/...
- 价值：相同请求命中缓存不烧 Neurons，统一日志看用量

## Email Routing
- 域名 shennian.cv，catch-all 转发到 QQ 邮箱（需在 QQ 邮箱点确认邮件后生效）
- 任意前缀 @shennian.cv 均可收信；只能收不能发

## Turnstile
- widget shennian-blog，sitekey 公开、secret 在 mykey

## 凭证
- global key 在 mykey cloudflare 账号下；wrangler OAuth 权限不含 AI Gateway/Email，平台件走 global key API
