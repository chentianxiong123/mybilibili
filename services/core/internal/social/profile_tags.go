package social

import (
	"context"
	"database/sql"
	"regexp"
	"strings"
)

// 标题关键词提取：ASCII 词（Go / AI / 4k 等）与中文 2-gram 组合，
// 只做轻量召回，不引入分词器。一次行为最多取 8 个关键词，避免画像膨胀。
var keywordPattern = regexp.MustCompile(`[a-z0-9]+|[\p{Han}]+`)

var keywordStopWords = map[string]bool{
	"the": true, "and": true, "for": true, "with": true, "from": true, "you": true,
}

func titleKeywords(title string) []string {
	words := keywordPattern.FindAllString(strings.ToLower(title), -1)
	out := make([]string, 0, len(words))
	for _, w := range words {
		if len(out) >= 8 {
			break
		}
		first := w[0]
		if first >= 'a' && first <= 'z' || first >= '0' && first <= '9' {
			if len(w) >= 2 && len(w) <= 20 && !keywordStopWords[w] {
				out = append(out, w)
			}
			continue
		}
		rs := []rune(w)
		if len(rs) <= 2 {
			out = append(out, w)
			continue
		}
		for i := 0; i+1 < len(rs) && len(out) < 8; i++ {
			out = append(out, string(rs[i:i+2]))
		}
	}
	return out
}

// manuscriptProfileHints 一次查询拿到稿件的 category_id + 分类名 + 已有标签 + 标题，
// 组装成画像 tags。查不到稿件时返回 (0, nil)，画像记录本身不影响互动主流程。
func manuscriptProfileHints(ctx context.Context, db *sql.DB, manuscriptID int64) (int64, []string) {
	var catID int64
	var categoryName, title, tagCSV string
	err := db.QueryRowContext(ctx, `
		SELECT COALESCE(m.category_id, 0), COALESCE(c.name, ''), COALESCE(m.title, ''),
		       COALESCE((SELECT string_agg(t.name, ',') FROM videos v
		                 JOIN video_tags vt ON vt.video_id = v.id
		                 JOIN tags t ON t.id = vt.tag_id
		                 WHERE v.manuscript_id = m.id), '')
		FROM manuscripts m LEFT JOIN categories c ON c.id = m.category_id
		WHERE m.id = $1`, manuscriptID).Scan(&catID, &categoryName, &title, &tagCSV)
	if err != nil {
		return 0, nil
	}

	tags := make([]string, 0, 10)
	seen := make(map[string]bool, 10)
	add := func(s string) {
		s = strings.TrimSpace(s)
		if s == "" || seen[s] {
			return
		}
		seen[s] = true
		tags = append(tags, s)
	}
	add(categoryName) // 分类名本身就是最稳定的兴趣标签
	for _, t := range strings.Split(tagCSV, ",") {
		add(t)
	}
	for _, t := range titleKeywords(title) {
		add(t)
	}
	return catID, tags
}
