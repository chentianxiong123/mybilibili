-- 一次性种子数据：按自然键建唯一索引（存量无重复时），配合下方 ON CONFLICT DO NOTHING，
-- 让本脚本重跑不会重复插入弹幕。
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM (
            SELECT video_id, manuscript_id, user_id, content, time, color, mode, created_at
            FROM danmaku
            GROUP BY 1, 2, 3, 4, 5, 6, 7, 8 HAVING COUNT(*) > 1
        ) d
    ) THEN
        CREATE UNIQUE INDEX IF NOT EXISTS idx_danmaku_seed_dedupe
            ON danmaku (video_id, manuscript_id, user_id, content, time, color, mode, created_at);
    END IF;
END
$$;

INSERT INTO danmaku (video_id, manuscript_id, user_id, content, time, color, mode, created_at) VALUES
(31, 14, 4, '你好', 0, '#ffffff', 0, '2026-03-18T06:40:36.562Z'),
(25, 10, 4, '小龙虾', 0, '#ffffff', 0, '2026-03-20T03:45:24.479Z'),
(25, 10, 6, 'openclaw', 33.136513, '#ffffff', 0, '2026-03-20T03:49:37.968Z'),
(31, 14, 5, '电压表', 23.356331, '#ffffff', 0, '2026-03-20T05:36:25.409Z'),
(31, 14, 5, '同款小米排插', 24.048618, '#ffffff', 0, '2026-03-20T05:36:59.664Z'),
(26, 11, 5, '你怎么看？', 0, '#ffffff', 0, '2026-03-22T12:04:12.325Z'),
(26, 11, 5, '大模型', 119.067119, '#ffffff', 0, '2026-03-22T12:04:21.529Z'),
(29, 12, 4, 'openclaw', 90.604689, '#ffffff', 0, '2026-05-08T15:22:08.007Z'),
(36, 29, 4, '乒乓球', 23.073065, '#ffffff', 0, '2026-05-08T15:24:27.633Z'),
(34, 27, 5, 'basketball', 8.52862, '#ffffff', 0, '2026-05-09T11:53:19.826Z'),
(34, 27, 5, '一段式投篮', 38.903784, '#A0EE00', 0, '2026-05-09T11:53:50.861Z'),
(25, 10, 4, '你好', 2.217859, '#ffffff', 0, '2026-05-10T01:30:37.023Z')
ON CONFLICT DO NOTHING;
