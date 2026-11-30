-- 用户双因素认证（TOTP，RFC 6238）
-- secret 用 AES-GCM 加密存储，密钥来自 TWOFA_ENCRYPTION_KEY（32 字节 hex）。
CREATE TABLE IF NOT EXISTS user_2fa (
    user_id BIGINT PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    secret TEXT NOT NULL,
    enabled BOOLEAN NOT NULL DEFAULT FALSE,
    recovery_codes TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_user_2fa_enabled ON user_2fa(enabled) WHERE enabled = TRUE;
