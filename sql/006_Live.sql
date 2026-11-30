CREATE TABLE IF NOT EXISTS live_rooms (
    id BIGSERIAL PRIMARY KEY,
    room_name VARCHAR(100) NOT NULL,
    room_code VARCHAR(10) UNIQUE NOT NULL,
    host_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    stream_key VARCHAR(64) UNIQUE NOT NULL,
    cover VARCHAR(255) NOT NULL DEFAULT '',
    category VARCHAR(50) NOT NULL DEFAULT '',
    max_seats INT NOT NULL DEFAULT 8,
    status INT NOT NULL DEFAULT 0,
    viewer_count INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 000 转储中的 live_rooms 列名/集合与 006 不同（user_id/cover_url，无 host_id/room_code/cover/max_seats）。
-- 采用增量补列 + 回填，保留转储数据，避免重建表。
ALTER TABLE live_rooms ADD COLUMN IF NOT EXISTS host_id BIGINT;
ALTER TABLE live_rooms ADD COLUMN IF NOT EXISTS room_code VARCHAR(10);
ALTER TABLE live_rooms ADD COLUMN IF NOT EXISTS cover VARCHAR(255) NOT NULL DEFAULT '';
ALTER TABLE live_rooms ADD COLUMN IF NOT EXISTS max_seats INT NOT NULL DEFAULT 8;
UPDATE live_rooms SET host_id = user_id WHERE host_id IS NULL AND user_id IS NOT NULL;
UPDATE live_rooms SET cover = cover_url WHERE cover = '' AND cover_url IS NOT NULL;
CREATE UNIQUE INDEX IF NOT EXISTS idx_live_rooms_room_code ON live_rooms(room_code) WHERE room_code IS NOT NULL;
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'fk_live_rooms_host')
       AND NOT EXISTS (
            SELECT 1 FROM live_rooms l LEFT JOIN users u ON l.host_id = u.id
             WHERE l.host_id IS NOT NULL AND u.id IS NULL
       ) THEN
        ALTER TABLE live_rooms ADD CONSTRAINT fk_live_rooms_host
            FOREIGN KEY (host_id) REFERENCES users(id) ON DELETE CASCADE;
    END IF;
END
$$;
-- 注：000 转储的 live_rooms.status 是 varchar(10)（'live'/'offline'），与 006 的 INT 不同；
-- 类型变更会破坏存量数据，这里保留原类型，仅补列/索引。

CREATE INDEX IF NOT EXISTS idx_live_rooms_host ON live_rooms(host_id);
CREATE INDEX IF NOT EXISTS idx_live_rooms_stream_key ON live_rooms(stream_key);
CREATE INDEX IF NOT EXISTS idx_live_rooms_status ON live_rooms(status, viewer_count DESC);

CREATE TABLE IF NOT EXISTS live_seats (
    id BIGSERIAL PRIMARY KEY,
    room_id BIGINT NOT NULL REFERENCES live_rooms(id) ON DELETE CASCADE,
    seat_index INT NOT NULL,
    user_id BIGINT REFERENCES users(id) ON DELETE SET NULL,
    status INT NOT NULL DEFAULT 0,
    muted BOOLEAN NOT NULL DEFAULT FALSE,
    joined_at TIMESTAMPTZ,
    UNIQUE(room_id, seat_index)
);

CREATE INDEX IF NOT EXISTS idx_live_seats_user ON live_seats(user_id);

CREATE TABLE IF NOT EXISTS live_linkmic (
    id BIGSERIAL PRIMARY KEY,
    room_id BIGINT NOT NULL,
    streamer_id BIGINT NOT NULL,
    viewer_id BIGINT NOT NULL,
    status INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 000 转储已建 live_linkmic 但没有 created_at（014 补的其它列转储已有）。
ALTER TABLE live_linkmic ADD COLUMN IF NOT EXISTS created_at TIMESTAMPTZ NOT NULL DEFAULT NOW();