-- 026_Partition_log_tables.sql
-- 为业务日志表添加时间分区（RANGE BY month）
-- 目标：防止单表无限增长，方便按月清理，适合老硬件
--
-- 幂等说明：原脚本无条件 DROP TABLE 再建分区表，整套迁移重跑会清空日志数据。
-- 现在按表当前状态处理：
--   * 表不存在        → 直接建分区表
--   * 已是分区表(relkind='p') → 跳过重建（保留数据）
--   * 是普通表        → 用临时表备份数据 → DROP 普通表 → 建分区表 → 回填数据
-- 额外创建 DEFAULT 分区，历史数据超出预建月份范围时也不会插入失败。

-- ========== login_logs ==========
DO $do$
DECLARE
    relkind "char";
    ddl text := $ddl$
CREATE TABLE public.login_logs (
    id BIGSERIAL,
    user_id BIGINT NOT NULL,
    ip VARCHAR(50) NOT NULL DEFAULT '',
    user_agent TEXT NOT NULL DEFAULT '',
    status INT NOT NULL DEFAULT 0,
    login_time TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (id, login_time)
) PARTITION BY RANGE (login_time)
$ddl$;
BEGIN
    SELECT c.relkind INTO relkind FROM pg_class c WHERE c.oid = to_regclass('public.login_logs');
    IF relkind IS NULL THEN
        EXECUTE ddl;
    ELSIF relkind <> 'p' THEN
        EXECUTE $sql$
            CREATE TEMP TABLE login_logs_mig AS
                SELECT id, user_id, ip, user_agent, status, login_time FROM public.login_logs
        $sql$;
        EXECUTE 'DROP TABLE public.login_logs CASCADE';
        EXECUTE ddl;
        EXECUTE $sql$
            INSERT INTO public.login_logs (id, user_id, ip, user_agent, status, login_time)
                SELECT id, user_id, ip, user_agent, status, login_time FROM login_logs_mig
        $sql$;
        EXECUTE 'DROP TABLE login_logs_mig';
    END IF;
END $do$;

CREATE TABLE IF NOT EXISTS login_logs_y2026m08 PARTITION OF login_logs
    FOR VALUES FROM ('2026-08-01') TO ('2026-09-01');
CREATE TABLE IF NOT EXISTS login_logs_y2026m09 PARTITION OF login_logs
    FOR VALUES FROM ('2026-09-01') TO ('2026-10-01');
CREATE TABLE IF NOT EXISTS login_logs_y2026m10 PARTITION OF login_logs
    FOR VALUES FROM ('2026-10-01') TO ('2026-11-01');
CREATE TABLE IF NOT EXISTS login_logs_default PARTITION OF login_logs DEFAULT;

CREATE INDEX IF NOT EXISTS idx_login_logs_user ON login_logs(user_id, login_time DESC);

-- ========== audit_logs ==========
DO $do$
DECLARE
    relkind "char";
    ddl text := $ddl$
CREATE TABLE public.audit_logs (
    id BIGSERIAL,
    operator_id BIGINT,
    operator_name VARCHAR(64) NOT NULL DEFAULT '',
    operator_role VARCHAR(64) NOT NULL DEFAULT '',
    module VARCHAR(64) NOT NULL,
    action VARCHAR(64) NOT NULL,
    target_type VARCHAR(64) NOT NULL DEFAULT '',
    target_id VARCHAR(128) NOT NULL DEFAULT '',
    request_method VARCHAR(16) NOT NULL DEFAULT '',
    request_uri VARCHAR(255) NOT NULL DEFAULT '',
    client_ip VARCHAR(64) NOT NULL DEFAULT '',
    user_agent VARCHAR(512) NOT NULL DEFAULT '',
    result INT NOT NULL DEFAULT 1,
    message VARCHAR(255) NOT NULL DEFAULT '',
    detail TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (id, created_at)
) PARTITION BY RANGE (created_at)
$ddl$;
BEGIN
    SELECT c.relkind INTO relkind FROM pg_class c WHERE c.oid = to_regclass('public.audit_logs');
    IF relkind IS NULL THEN
        EXECUTE ddl;
    ELSIF relkind <> 'p' THEN
        EXECUTE $sql$
            CREATE TEMP TABLE audit_logs_mig AS
                SELECT id, operator_id,
                       COALESCE(operator_name, '')::varchar(64) AS operator_name,
                       COALESCE(operator_role, '')::varchar(64) AS operator_role,
                       COALESCE(module, '')::varchar(64) AS module,
                       COALESCE(action, '')::varchar(64) AS action,
                       COALESCE(target_type, '')::varchar(64) AS target_type,
                       COALESCE(target_id, '')::varchar(128) AS target_id,
                       COALESCE(request_method, '')::varchar(16) AS request_method,
                       COALESCE(request_uri, '')::varchar(255) AS request_uri,
                       COALESCE(client_ip, '')::varchar(64) AS client_ip,
                       COALESCE(user_agent, '')::varchar(512) AS user_agent,
                       COALESCE(result, 1)::int AS result,
                       COALESCE(message, '')::varchar(255) AS message,
                       COALESCE(detail, '')::text AS detail,
                       created_at
                  FROM public.audit_logs
        $sql$;
        EXECUTE 'DROP TABLE public.audit_logs CASCADE';
        EXECUTE ddl;
        EXECUTE $sql$
            INSERT INTO public.audit_logs (
                id, operator_id, operator_name, operator_role, module, action,
                target_type, target_id, request_method, request_uri, client_ip,
                user_agent, result, message, detail, created_at)
                SELECT id, operator_id, operator_name, operator_role, module, action,
                       target_type, target_id, request_method, request_uri, client_ip,
                       user_agent, result, message, detail, created_at
                  FROM audit_logs_mig
        $sql$;
        EXECUTE 'DROP TABLE audit_logs_mig';
    END IF;
END $do$;

CREATE TABLE IF NOT EXISTS audit_logs_y2026m08 PARTITION OF audit_logs
    FOR VALUES FROM ('2026-08-01') TO ('2026-09-01');
CREATE TABLE IF NOT EXISTS audit_logs_y2026m09 PARTITION OF audit_logs
    FOR VALUES FROM ('2026-09-01') TO ('2026-10-01');
CREATE TABLE IF NOT EXISTS audit_logs_default PARTITION OF audit_logs DEFAULT;

CREATE INDEX IF NOT EXISTS idx_audit_logs_operator ON audit_logs(operator_id);
CREATE INDEX IF NOT EXISTS idx_audit_logs_module ON audit_logs(module, action);
CREATE INDEX IF NOT EXISTS idx_audit_logs_created ON audit_logs(created_at DESC);

-- ========== ai_usage_logs ==========
DO $do$
DECLARE
    relkind "char";
    ddl text := $ddl$
CREATE TABLE public.ai_usage_logs (
    id BIGSERIAL,
    feature VARCHAR(50) NOT NULL,
    user_id BIGINT NOT NULL DEFAULT 0,
    token_count INT NOT NULL DEFAULT 0,
    model VARCHAR(50) NOT NULL DEFAULT '',
    duration_ms INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (id, created_at)
) PARTITION BY RANGE (created_at)
$ddl$;
BEGIN
    SELECT c.relkind INTO relkind FROM pg_class c WHERE c.oid = to_regclass('public.ai_usage_logs');
    IF relkind IS NULL THEN
        EXECUTE ddl;
    ELSIF relkind <> 'p' THEN
        EXECUTE $sql$
            CREATE TEMP TABLE ai_usage_logs_mig AS
                SELECT id, LEFT(COALESCE(feature, ''), 50) AS feature,
                       COALESCE(user_id, 0) AS user_id,
                       COALESCE(token_count, 0) AS token_count,
                       LEFT(COALESCE(model, ''), 50) AS model,
                       COALESCE(duration_ms, 0) AS duration_ms,
                       created_at
                  FROM public.ai_usage_logs
        $sql$;
        EXECUTE 'DROP TABLE public.ai_usage_logs CASCADE';
        EXECUTE ddl;
        EXECUTE $sql$
            INSERT INTO public.ai_usage_logs (id, feature, user_id, token_count, model, duration_ms, created_at)
                SELECT id, feature, user_id, token_count, model, duration_ms, created_at
                  FROM ai_usage_logs_mig
        $sql$;
        EXECUTE 'DROP TABLE ai_usage_logs_mig';
    END IF;
END $do$;

CREATE TABLE IF NOT EXISTS ai_usage_logs_y2026m08 PARTITION OF ai_usage_logs
    FOR VALUES FROM ('2026-08-01') TO ('2026-09-01');
CREATE TABLE IF NOT EXISTS ai_usage_logs_y2026m09 PARTITION OF ai_usage_logs
    FOR VALUES FROM ('2026-09-01') TO ('2026-10-01');
CREATE TABLE IF NOT EXISTS ai_usage_logs_default PARTITION OF ai_usage_logs DEFAULT;

CREATE INDEX IF NOT EXISTS idx_usage_logs_feature ON ai_usage_logs(feature, created_at);

-- 保留策略建议（可在 scheduler 或 cron 里执行）：
-- 保留 login_logs 最近 6 个月，audit_logs 12 个月，ai_usage_logs 3 个月。
-- 示例（需手动/定时）：
--   DROP TABLE IF EXISTS login_logs_y2026m01;
--   ... 旧分区

COMMENT ON TABLE login_logs IS '用户登录历史（分区表，按 login_time 月度）';
COMMENT ON TABLE audit_logs IS '管理员审计日志（分区表，按 created_at 月度）';
COMMENT ON TABLE ai_usage_logs IS 'AI 用量日志（分区表，按 created_at 月度）';
