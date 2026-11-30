package auth

import (
	"bytes"
	"io"
	"log"
	"net/http"
	"regexp"
	"strings"

	"mybilibili/pkg/config"
)

// 应用层 WAF（检测 + 记录 + 拒绝，不改写请求）。
//
// 设计取舍：
//   - 只对"非内容提交端点"（登录/注册/后台/搜索/推荐）做 SQLi/XSS 严格检查。
//     评论、弹幕、投稿正文走内容审核流程，不能用关键词规则误杀用户创作。
//   - 路径遍历、扫描器 UA、超长 URL/header 属于传输层特征，对所有端点生效；
//     但白名单路径整体跳过（见 wafBypassPath）。
//   - 命中后在 block 模式返回 403 + 统一响应包络，并把事件计入 IP 信誉；
//     detect 模式只打日志，不扣分也不拒绝，便于灰度观察误报。
//
// 配置：WAF_ENABLED=true|false，WAF_MODE=block|detect，
// WAF_BYPASS_PREFIXES=逗号分隔的附加白名单前缀。

const (
	wafMaxURILen       = 4096
	wafMaxHeaderLen    = 8192
	wafMaxTotalHeaders = 32 * 1024
	wafMaxBodyInspect  = 64 << 10 // 只检查 JSON body 前 64KB，剩余部分仍原样交给下游
)

var (
	// RE2 线性时间匹配，不存在灾难性回溯；注意 `--` 只在引号/空白/结尾处命中，
	// 降低正常内容中连字符造成的误报。
	wafSQLiPattern = regexp.MustCompile(`(?i)(?:'\s*(?:or|and)\s+\d+\s*=\s*\d+|\bunion\s+(?:all\s+)?select\b|\b(?:sleep|benchmark|pg_sleep)\s*\(|;\s*(?:drop|delete|update|insert)\s|'--|--\s|--$|/\*.*?\*/)`)
	wafXSSPattern  = regexp.MustCompile(`(?i)(?:<\s*script\b|javascript\s*:|on(?:error|load|click|focus)\s*=|<\s*iframe\b)`)
	// 同时覆盖裸 ../ 与各种编码（%2e%2e、%252e%252e、..%2f）。
	wafTraversalPattern = regexp.MustCompile(`(?i)(?:\.\./|\.\.\\|%2e%2e|%252e%252e|\.\.%2f|%2f%2e%2e)`)
	wafScannerUAPattern = regexp.MustCompile(`(?i)(?:sqlmap|nikto|masscan|nmap|acunetix|nessus|dirbuster|wpscan|havij|netsparker|zgrab|gobuster)`)
)

// wafStrictPrefixes SQLi/XSS 严格检查的端点前缀。
// 这些端点要么处理凭证，要么处理查询参数/管理操作，正常输入不应包含攻击载荷。
var wafStrictPrefixes = []string{
	"/api/v1/user/login",
	"/api/v1/user/register",
	"/api/v1/admin/",
	"/api/v1/search/",
	"/api/v1/recommend/",
	"/api/v1/auth/",
}

// wafBypassPrefixes 内容提交类端点整体跳过 WAF。
// 理由：用户评论/弹幕/投稿正文里出现 `<script>` 或 "union select" 是正常表达，
// 平台已有内容审核 + 富文本转义流程，用请求级关键词拦截只会误伤创作者。
var wafBypassPrefixes = []string{
	"/api/v1/comment/",
	"/api/v1/dynamic/comment/",
	"/api/v1/article/comment/",
	"/api/v1/article/save",
	"/api/v1/danmaku/",
}

type wafFinding struct {
	Rule   string
	Detail string
}

func wafEnabled() bool { return config.Bool("WAF_ENABLED", true) }

// wafBlocking 只有显式 detect 才灰度放行；未知值按 block 处理（安全默认）。
func wafBlocking() bool {
	return !strings.EqualFold(strings.TrimSpace(config.String("WAF_MODE", "block")), "detect")
}

// wafBypassPath 判断路径是否属于内容提交白名单。
// 内置 `/api/v1/manuscript/{id}/comment` 通配形式，并支持配置追加前缀。
func wafBypassPath(path string) bool {
	for _, p := range wafBypassPrefixes {
		if strings.HasPrefix(path, p) {
			return true
		}
	}
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) >= 5 && parts[0] == "api" && parts[1] == "v1" &&
		parts[2] == "manuscript" && parts[4] == "comment" {
		return true
	}
	for _, p := range strings.Split(config.String("WAF_BYPASS_PREFIXES", ""), ",") {
		p = strings.TrimSpace(p)
		if p != "" && strings.HasPrefix(path, p) {
			return true
		}
	}
	return false
}

func wafStrictPath(path string) bool {
	for _, p := range wafStrictPrefixes {
		if strings.HasPrefix(path, p) {
			return true
		}
	}
	return false
}

// inspectWAF 检查请求，命中返回首个规则；未命中返回 nil。
// 注意：为检查 JSON body 会临时读取并原样恢复 r.Body，下游读取不受影响。
func inspectWAF(r *http.Request) *wafFinding {
	if r == nil || r.URL == nil {
		return nil
	}
	path := r.URL.Path
	if wafBypassPath(path) {
		return nil
	}

	// 1) 传输层特征：所有端点生效。
	if len(r.URL.RequestURI()) > wafMaxURILen {
		return &wafFinding{Rule: "long-url", Detail: "request URI too long"}
	}
	totalHeaders := 0
	for name, values := range r.Header {
		if len(name) > wafMaxHeaderLen {
			return &wafFinding{Rule: "long-header", Detail: "header name too long"}
		}
		totalHeaders += len(name)
		for _, v := range values {
			totalHeaders += len(v)
			if len(v) > wafMaxHeaderLen {
				return &wafFinding{Rule: "long-header", Detail: "header value too long"}
			}
		}
	}
	if totalHeaders > wafMaxTotalHeaders {
		return &wafFinding{Rule: "long-header", Detail: "headers too large"}
	}
	if ua := r.UserAgent(); wafScannerUAPattern.MatchString(ua) {
		return &wafFinding{Rule: "scanner-ua", Detail: "suspicious scanner user agent"}
	}
	if wafTraversalPattern.MatchString(r.URL.EscapedPath()) || wafTraversalPattern.MatchString(path) {
		return &wafFinding{Rule: "path-traversal", Detail: "traversal sequence in path"}
	}
	if wafTraversalPattern.MatchString(r.URL.RawQuery) {
		return &wafFinding{Rule: "path-traversal", Detail: "traversal sequence in query"}
	}
	query := r.URL.Query()
	for key, values := range query {
		if wafTraversalPattern.MatchString(key) {
			return &wafFinding{Rule: "path-traversal", Detail: "traversal sequence in query key"}
		}
		for _, v := range values {
			if wafTraversalPattern.MatchString(v) {
				return &wafFinding{Rule: "path-traversal", Detail: "traversal sequence in query value"}
			}
		}
	}

	// 2) 载荷特征：仅严格端点检查 query string 与 JSON body。
	if !wafStrictPath(path) {
		return nil
	}
	for key, values := range query {
		if wafSQLiPattern.MatchString(key) || wafSQLiPattern.MatchString(strings.Join(values, " ")) {
			return &wafFinding{Rule: "sqli", Detail: "SQL injection pattern in query"}
		}
		if wafXSSPattern.MatchString(key) || wafXSSPattern.MatchString(strings.Join(values, " ")) {
			return &wafFinding{Rule: "xss", Detail: "XSS pattern in query"}
		}
	}
	if r.Body == nil || !strings.Contains(r.Header.Get("Content-Type"), "application/json") {
		return nil
	}
	original := r.Body
	body, _ := io.ReadAll(io.LimitReader(original, wafMaxBodyInspect))
	r.Body = io.NopCloser(io.MultiReader(bytes.NewReader(body), original))
	if wafSQLiPattern.Match(body) {
		return &wafFinding{Rule: "sqli", Detail: "SQL injection pattern in JSON body"}
	}
	if wafXSSPattern.Match(body) {
		return &wafFinding{Rule: "xss", Detail: "XSS pattern in JSON body"}
	}
	return nil
}

// wafCheck 是 IdentityMiddleware 的入口：统一记录命中日志，由调用方决定拒绝与否。
func wafCheck(r *http.Request) *wafFinding {
	if !wafEnabled() {
		return nil
	}
	f := inspectWAF(r)
	if f == nil {
		return nil
	}
	ip := ClientIPFromRequest(r)
	path := ""
	if r != nil && r.URL != nil {
		path = r.URL.Path
	}
	mode := "detect"
	if wafBlocking() {
		mode = "block"
	}
	log.Printf("auth: WAF hit rule=%s detail=%s ip=%s path=%s mode=%s",
		f.Rule, f.Detail, ip, path, mode)
	return f
}
