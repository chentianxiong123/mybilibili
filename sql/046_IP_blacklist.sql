-- IP 黑名单：管理员封禁的客户端 IP（精确地址，不支持 CIDR）。
-- 运行时拦截由 shared/pkg/auth 的 IPBlockStore（Redis/进程内）承担；
-- 本表是持久化的事实来源，供管理端列表与重启后核对。
CREATE TABLE IF NOT EXISTS ip_blacklist (
    id          BIGSERIAL PRIMARY KEY,
    ip          VARCHAR(64) NOT NULL UNIQUE,
    reason      VARCHAR(200) NOT NULL DEFAULT '',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at  TIMESTAMPTZ,              -- NULL = 永久封禁
    operator_id BIGINT NOT NULL DEFAULT 0 -- admin_users.id
);
CREATE INDEX IF NOT EXISTS idx_ip_blacklist_created_at ON ip_blacklist(created_at DESC);
