# cf-embedding-worker

Cloudflare Workers AI Qwen3 Embedding 0.6B 嵌入代理。部署到 Cloudflare Workers，通过 Workers AI 调用 `@cf/qwen/qwen3-embedding-0.6b`，并绑定 Vectorize 索引 `qwen3-embedding-index`。

线上地址：https://embed.shennian.cv（自定义域名；workers.dev 本地被墙且路由已关闭）

## 鉴权

所有接口要求 `Authorization: Bearer <API_KEY>`，无/错密钥返回 401。密钥经 `wrangler secret put API_KEY` 注入，不入仓库。

## 部署

```bash
cd external/cf-embedding-worker
wrangler secret put API_KEY   # 首次/换密钥时
wrangler deploy
```

wrangler.toml 已绑：AI binding、Vectorize binding `VECTORIZE_INDEX`、自定义域名 embed.shennian.cv。

## 接口

- `POST /v1/embeddings`：OpenAI 兼容嵌入，body `{"input": "文本"}` 或数组
- `POST /insert`、`POST /query`：Vectorize 插入/相似查询（见 src/index.js）
- `GET /`：测试页面（同样要鉴权）

```bash
curl -X POST https://embed.shennian.cv/v1/embeddings \
  -H "Authorization: Bearer <API_KEY>" \
  -H "Content-Type: application/json" \
  -d '{"input":"你好世界"}'
```

注：本 Worker 最初在 Cloudflare 网页编辑器创建，2026-12-31 拉回本地纳入版本管理并加鉴权/自定义域名。
