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
## API 统一规范（2026-12-31）
全部 Worker 统一：Bearer 鉴权；GET / 返回服务文档 JSON；GET /v1/models 模型列表（AI 服务）；错误 OpenAI 格式 {error:{message,type,code}}；主端点走流行标准，根路径 POST 保留旧兼容。

| 服务 | 标准端点 | 格式 |
|---|---|---|
| llm | POST /v1/chat/completions | OpenAI |
| embed | POST /v1/embeddings | OpenAI {input} |
| whisper | POST /v1/audio/transcriptions | OpenAI multipart file |
| tts | POST /v1/audio/speech | OpenAI {input,voice} -> wav |
| img | POST /v1/images/generations | OpenAI {prompt} -> {data:[{b64_json}]} |
| rerank | POST /v1/rerank | Cohere {query,documents} -> {results:[{index,relevance_score}]} |
| translate | POST /v1/translations | {text,source_lang,target_lang} |
| vision | POST /v1/vision | {image:base64,prompt} |
| browser | POST /v1/browser | {url,mode} |
| go | /api/links | REST |
| cron | / /check | 状态 |
