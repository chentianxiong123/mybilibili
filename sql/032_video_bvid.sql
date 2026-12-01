-- 032: videos 表增加 bvid（B 站风格 BV 号），对外暴露；内部 id 保留。
-- 回填由应用层完成（base58 生成是 Go 逻辑，SQL 无法实现）。
ALTER TABLE videos ADD COLUMN IF NOT EXISTS bvid VARCHAR(14);
CREATE UNIQUE INDEX IF NOT EXISTS idx_videos_bvid ON videos(bvid) WHERE bvid IS NOT NULL;
