# cf-monitor-worker

定时探活 Worker：Cron 每 10 分钟检查博客与两个 AI Worker，结果存 KV。

- 地址：https://cron.shennian.cv（Bearer 鉴权，无/错密钥 401）
- GET / 最新结果；GET /check 立即探活一次
- 密钥经 wrangler secret 注入，不入仓库
- 部署：cd external/cf-monitor-worker && wrangler deploy
