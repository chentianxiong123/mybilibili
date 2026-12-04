-- Restore the six default home carousel entries from carousel.json when they
-- are missing. Existing admin-managed rows with the same image URL are kept.
INSERT INTO banner_images (title, image_url, link_url, sort_order, type, status)
SELECT seed.title, seed.image_url, seed.link_url, seed.sort_order, 1, 1
FROM (VALUES
    ('github短视频生成工具', '/uploads/manuscripts/31/cover.webp', '/video/31', 1),
    ('少儿乒乓球训练', '/uploads/manuscripts/29/cover.webp', '/video/29', 2),
    ('投篮力线错误？这样改！', '/uploads/manuscripts/27/cover.webp', '/video/27', 3),
    ('把 OpenClaw 翻译成“小龙虾”的，出来挨打', '/uploads/manuscripts/12/cover.webp', '/video/12', 4),
    ('无限零成本token，我给OpenClaw换了个永久家', '/uploads/manuscripts/10/cover.webp', '/video/10', 5),
    ('每天学习一个电子知识，今天学习如何测电压', '/uploads/manuscripts/14/cover.webp', '/video/14', 6)
) AS seed(title, image_url, link_url, sort_order)
WHERE NOT EXISTS (
    SELECT 1
    FROM banner_images existing
    WHERE existing.type = 1
      AND existing.image_url = seed.image_url
);
