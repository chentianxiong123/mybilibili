-- 数据修复：让 MySQL 数据与 Go 代码兼容

-- 1. 一次性数据修复：只把已知明文/弱口令升级为 admin123 的 SHA256；
--    绝不覆盖 bcrypt 等已有哈希，并用标记表保证整套序列重跑也不会再次改密码。
--    历史上这里无条件 UPDATE，重跑迁移会把所有账号打回弱口令（永久后门），已移除。
DO $$
BEGIN
    IF to_regclass('public.migration_one_time_fixes') IS NULL THEN
        CREATE TABLE migration_one_time_fixes (
            name TEXT PRIMARY KEY,
            applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
        );
    END IF;

    IF NOT EXISTS (SELECT 1 FROM migration_one_time_fixes WHERE name = '030_password_fix') THEN
        UPDATE users SET password = '240be518fabd2724ddb6f04eeb1da5967448d7e831c08c8fa822809f74c720a9'
         WHERE password IS NULL OR password = ''
            OR password IN ('admin123', '123456', '12345678', 'password', '123123');
        UPDATE admin_users SET password = '240be518fabd2724ddb6f04eeb1da5967448d7e831c08c8fa822809f74c720a9'
         WHERE password IS NULL OR password = ''
            OR password IN ('admin123', '123456', '12345678', 'password', '123123');
        INSERT INTO migration_one_time_fixes (name) VALUES ('030_password_fix')
        ON CONFLICT (name) DO NOTHING;
    END IF;
END
$$;

-- 2. 迁移 favorite_manuscripts 数据到 favorite_folder_videos
INSERT INTO favorite_folder_videos (folder_id, manuscript_id, created_at)
SELECT folder_id, manuscript_id, created_at
FROM favorite_manuscripts
ON CONFLICT DO NOTHING;

-- 3. 添加默认推荐配置
INSERT INTO recommend_configs (config_key, config_json, updated_by)
VALUES ('default', '{"strategy":"popular","limit":20}', 'system')
ON CONFLICT (config_key) DO NOTHING;