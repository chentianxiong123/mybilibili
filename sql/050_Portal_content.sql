-- Editorial content for the local activity, classroom and community pages.
-- No official activities, paid courses or announcements are imported.
CREATE TABLE IF NOT EXISTS portal_entries (
    id BIGSERIAL PRIMARY KEY,
    kind VARCHAR(20) NOT NULL CHECK (kind IN ('activity', 'course', 'announcement', 'rule')),
    title VARCHAR(120) NOT NULL,
    summary TEXT NOT NULL DEFAULT '',
    content TEXT NOT NULL DEFAULT '',
    cover_url TEXT NOT NULL DEFAULT '',
    category VARCHAR(40) NOT NULL DEFAULT '',
    tags JSONB NOT NULL DEFAULT '[]',
    manuscript_id BIGINT REFERENCES manuscripts(id) ON DELETE SET NULL,
    starts_at TIMESTAMPTZ,
    ends_at TIMESTAMPTZ,
    sort_order INT NOT NULL DEFAULT 0,
    published BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CHECK (ends_at IS NULL OR starts_at IS NULL OR ends_at > starts_at)
);
CREATE INDEX IF NOT EXISTS idx_portal_entries_kind ON portal_entries(kind, published, sort_order, id DESC);
CREATE TABLE IF NOT EXISTS portal_activity_participants (
    entry_id BIGINT NOT NULL REFERENCES portal_entries(id) ON DELETE CASCADE,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (entry_id, user_id)
);
