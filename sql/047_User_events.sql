-- 埋点事件表：前端 SDK 上报的 PV / 点击 / 曝光，按 occurred_at 月度分区。
-- 与 026_Partition_log_tables.sql 的做法一致：分区表 + DEFAULT 兜底分区 +
-- (id, occurred_at) 复合主键（分区键必须进主键）。
-- 幂等：重复执行只补分区/索引，不清空数据；若历史存在同名的普通表则先备份回填。
DO $do$
DECLARE
    relkind "char";
    ddl text := $ddl$
CREATE TABLE public.user_events (
    id          BIGSERIAL,
    event       VARCHAR(32)  NOT NULL,               -- page_view / click / impression
    page        VARCHAR(255) NOT NULL,
    target      VARCHAR(255) NOT NULL DEFAULT '',
    props       JSONB        NOT NULL DEFAULT '{}'::jsonb,
    user_id     BIGINT       NOT NULL DEFAULT 0,      -- 0 = 未登录，服务端从 X-User-Id 补齐
    session_id  VARCHAR(128) NOT NULL DEFAULT '',
    ip          VARCHAR(64)  NOT NULL DEFAULT '',
    user_agent  VARCHAR(512) NOT NULL DEFAULT '',
    occurred_at TIMESTAMPTZ  NOT NULL DEFAULT NOW(),  -- 客户端事件时间（服务端校验窗口）
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),  -- 服务端入库时间
    PRIMARY KEY (id, occurred_at)
) PARTITION BY RANGE (occurred_at)
$ddl$;
BEGIN
    SELECT c.relkind INTO relkind FROM pg_class c WHERE c.oid = to_regclass('public.user_events');
    IF relkind IS NULL THEN
        EXECUTE ddl;
    ELSIF relkind <> 'p' THEN
        EXECUTE $sql$
            CREATE TEMP TABLE user_events_mig AS
                SELECT id, event, page, target, props, user_id, session_id, ip, user_agent, occurred_at, created_at
                  FROM public.user_events
        $sql$;
        EXECUTE 'DROP TABLE public.user_events CASCADE';
        EXECUTE ddl;
        EXECUTE $sql$
            INSERT INTO public.user_events (
                id, event, page, target, props, user_id, session_id, ip, user_agent, occurred_at, created_at)
                SELECT id, LEFT(COALESCE(event, ''), 32), LEFT(COALESCE(page, ''), 255),
                       LEFT(COALESCE(target, ''), 255),
                       CASE WHEN props IS NULL THEN '{}'::jsonb ELSE props END,
                       COALESCE(user_id, 0), LEFT(COALESCE(session_id, ''), 128),
                       LEFT(COALESCE(ip, ''), 64), LEFT(COALESCE(user_agent, ''), 512),
                       occurred_at, COALESCE(created_at, NOW())
                  FROM user_events_mig
        $sql$;
        EXECUTE 'DROP TABLE user_events_mig';
    END IF;
END $do$;

-- 预建当月及前后各一个月的分区；窗口外的时间戳落 DEFAULT，不会丢事件。
CREATE TABLE IF NOT EXISTS user_events_y2026m10 PARTITION OF user_events
    FOR VALUES FROM ('2026-10-01') TO ('2026-11-01');
CREATE TABLE IF NOT EXISTS user_events_y2026m11 PARTITION OF user_events
    FOR VALUES FROM ('2026-11-01') TO ('2026-12-01');
CREATE TABLE IF NOT EXISTS user_events_y2026m12 PARTITION OF user_events
    FOR VALUES FROM ('2026-12-01') TO ('2027-01-01');
CREATE TABLE IF NOT EXISTS user_events_default PARTITION OF user_events DEFAULT;

-- 运营/排障查询：按用户看行为轨迹、按事件类型看分布（分区表上的索引会建到各分区）。
CREATE INDEX IF NOT EXISTS idx_user_events_user ON user_events(user_id, occurred_at DESC);
CREATE INDEX IF NOT EXISTS idx_user_events_event ON user_events(event, occurred_at DESC);

COMMENT ON TABLE user_events IS '前端埋点事件（PV/点击/曝光，按 occurred_at 月度分区）';
