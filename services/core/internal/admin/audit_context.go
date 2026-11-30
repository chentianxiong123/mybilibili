package admin

import (
	"net"
	"net/http"
	"strings"
	"time"

	"mybilibili/pkg/config"
)

// auditRequestMeta 保存从 HTTP 请求中提取的审计上下文。
type auditRequestMeta struct {
	ClientIP      string
	UserAgent     string
	RequestMethod string
	RequestURI    string
}

// trustedProxyMatch 判断 ip 是否落在可信代理集合内。集合由 TRUSTED_PROXIES
// 配置提供（逗号分隔的 IP / CIDR），留空表示没有任何可信代理。
func trustedProxyMatch(ip string, trusted []*net.IPNet) bool {
	parsed := net.ParseIP(ip)
	if parsed == nil {
		return false
	}
	for _, n := range trusted {
		if n.Contains(parsed) {
			return true
		}
	}
	return false
}

func parseTrustedProxies(raw string) []*net.IPNet {
	var out []*net.IPNet
	for _, part := range strings.Split(raw, ",") {
		s := strings.TrimSpace(part)
		if s == "" {
			continue
		}
		if strings.Contains(s, "/") {
			if _, n, err := net.ParseCIDR(s); err == nil {
				out = append(out, n)
			}
			continue
		}
		if ip := net.ParseIP(s); ip != nil {
			bits := 128
			if ip.To4() != nil {
				bits = 32
			}
			out = append(out, &net.IPNet{IP: ip, Mask: net.CIDRMask(bits, bits)})
		}
	}
	return out
}

func remoteHost(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil && host != "" {
		return host
	}
	return r.RemoteAddr
}

// auditMetaFromRequest 从请求提取审计字段。
//
// X-Forwarded-For 由客户端任意伪造，默认完全忽略，只记录 RemoteAddr。
// 只有当前端 Straight peer（RemoteAddr）命中 TRUSTED_PROXIES 时才从右往左
// 跳过可信代理、取第一个不可信地址；这样攻击者自己带上的 XFF 不会被采信。
func auditMetaFromRequest(r *http.Request) auditRequestMeta {
	if r == nil {
		return auditRequestMeta{}
	}
	meta := auditRequestMeta{
		ClientIP:      remoteHost(r),
		UserAgent:     r.UserAgent(),
		RequestMethod: r.Method,
		RequestURI:    r.URL.RequestURI(),
	}
	trusted := parseTrustedProxies(config.String("TRUSTED_PROXIES", ""))
	if len(trusted) == 0 || !trustedProxyMatch(meta.ClientIP, trusted) {
		return meta
	}
	for _, part := range strings.Split(r.Header.Get("X-Forwarded-For"), ",") {
		candidate := strings.TrimSpace(part)
		if candidate == "" || trustedProxyMatch(candidate, trusted) {
			continue
		}
		meta.ClientIP = candidate
		break
	}
	return meta
}

// auditStartFromTimeRange 将前端时间范围快捷项换算为起始时间（RFC3339）。
// 显式 startTime/endTime 优先于 time_range。
func auditStartFromTimeRange(value string, now time.Time) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "1h":
		return now.Add(-time.Hour).UTC().Format(time.RFC3339), true
	case "24h", "1d", "today":
		return now.Add(-24 * time.Hour).UTC().Format(time.RFC3339), true
	case "7d", "week":
		return now.Add(-7 * 24 * time.Hour).UTC().Format(time.RFC3339), true
	case "30d", "month":
		return now.Add(-30 * 24 * time.Hour).UTC().Format(time.RFC3339), true
	case "90d":
		return now.Add(-90 * 24 * time.Hour).UTC().Format(time.RFC3339), true
	default:
		return "", false
	}
}
