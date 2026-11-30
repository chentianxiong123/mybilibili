package observability

import (
	"regexp"
	"strings"
)

// normalizePath 把请求路径归一化为低基数的指标 label：
//   - gin 路由：调用方传入 c.FullPath()（路由模板，如 /api/v1/video/:id）时原样保留；
//   - net/http：无路由模板可用，用正则把路径段中的动态 ID（数字 / UUID / hex）
//     替换为 :id，避免把 /api/v1/video/123 与 /api/v1/video/456 记成两个序列。
//
// 未匹配路由（FullPath 为空）时走与 net/http 相同的清洗逻辑。
func normalizePath(p string) string {
	if p == "" {
		return "unknown"
	}
	// 已是路由模板（含 :param 或 *wildcard），无需再清洗。
	if strings.Contains(p, ":") || strings.Contains(p, "*") {
		return p
	}
	return scrubPath(p)
}

var (
	// UUID：8-4-4-4-12 十六进制，大小写不敏感。
	uuidSegmentRE = regexp.MustCompile(`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
	// 纯数字 ID。
	numericSegmentRE = regexp.MustCompile(`^[0-9]+$`)
	// 长 hex ID（>=12 位），短 hex（如 deadbeef）保留以免误伤静态路由。
	hexSegmentRE = regexp.MustCompile(`(?i)^[0-9a-f]{12,}$`)
	// 常见复合 ID：123-abc、123_abc 等（数字开头的短横线/下划线组合）。
	compoundIDRE = regexp.MustCompile(`^[0-9]+[-_][A-Za-z0-9_-]+$`)
)

// scrubPath 按 / 切分路径段，把明显是 ID 的段替换成 :id。
func scrubPath(p string) string {
	parts := strings.Split(p, "/")
	for i, seg := range parts {
		if isDynamicSegment(seg) {
			parts[i] = ":id"
		}
	}
	return strings.Join(parts, "/")
}

func isDynamicSegment(seg string) bool {
	switch {
	case uuidSegmentRE.MatchString(seg),
		numericSegmentRE.MatchString(seg),
		hexSegmentRE.MatchString(seg),
		compoundIDRE.MatchString(seg):
		return true
	default:
		return false
	}
}
