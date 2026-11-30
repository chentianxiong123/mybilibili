package admin

import (
	"encoding/json"
	"net"
	"net/http"
	"strings"
	"time"

	"mybilibili/pkg/auth"
	"mybilibili/pkg/httputil"
)

// IPBlacklistHandler IP 黑名单管理端点，独立于 admin_handler.go 实现，
// 避免与审计模块改动冲突。路由须由调用方 Register 到主 mux。
type IPBlacklistHandler struct {
	admin *Handler // 复用权限校验与审计写入，不修改 admin_handler.go
}

func NewIPBlacklistHandler(svc *Service, jwt *auth.JWT) *IPBlacklistHandler {
	return &IPBlacklistHandler{admin: NewHandler(svc, jwt)}
}

func (h *IPBlacklistHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("/api/v1/admin/ip-blacklist", h.handle)
}

type ipBlacklistEntry struct {
	IP         string `json:"ip"`
	Reason     string `json:"reason"`
	CreatedAt  string `json:"created_at"`
	ExpiresAt  string `json:"expires_at"`
	OperatorID int64  `json:"operator_id"`
}

type ipBlacklistRequest struct {
	IP        string `json:"ip"`
	Reason    string `json:"reason"`
	ExpiresAt string `json:"expires_at"`
}

func normalizeBlacklistIP(raw string) (string, bool) {
	raw = strings.TrimSpace(raw)
	parsed := net.ParseIP(raw)
	if parsed == nil {
		return "", false
	}
	return parsed.String(), true
}

func parseBlacklistExpiry(raw string) (time.Time, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return time.Time{}, nil
	}
	return time.Parse(time.RFC3339, raw)
}

func (h *IPBlacklistHandler) handle(w http.ResponseWriter, r *http.Request) {
	operatorID, ok := h.admin.CheckPermission(r, "security:manage")
	if !ok {
		httputil.WriteError(w, http.StatusForbidden, "forbidden")
		return
	}
	switch r.Method {
	case http.MethodGet:
		h.list(w, r)
	case http.MethodPost:
		h.block(w, r, operatorID)
	case http.MethodDelete:
		h.unblock(w, r, operatorID)
	default:
		httputil.WriteError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

// list 以 PostgreSQL 表为准（重启后仍能看到全部记录），缓存 store 只负责快速拦截。
func (h *IPBlacklistHandler) list(w http.ResponseWriter, r *http.Request) {
	page, size := httputil.ParsePageParams(r)
	offset := httputil.PageOffset(page, size)
	db := h.admin.svc.repo.db
	rows, err := db.QueryContext(r.Context(),
		`SELECT ip, COALESCE(reason,''), to_char(created_at, 'YYYY-MM-DD"T"HH24:MI:SS"Z"'),
		        COALESCE(to_char(expires_at, 'YYYY-MM-DD"T"HH24:MI:SS"Z"'), ''), operator_id
		 FROM ip_blacklist ORDER BY created_at DESC LIMIT $1 OFFSET $2`, size, offset)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "查询黑名单失败")
		return
	}
	defer rows.Close()
	list := []ipBlacklistEntry{}
	for rows.Next() {
		var e ipBlacklistEntry
		if err := rows.Scan(&e.IP, &e.Reason, &e.CreatedAt, &e.ExpiresAt, &e.OperatorID); err != nil {
			continue
		}
		list = append(list, e)
	}
	var total int64
	_ = db.QueryRowContext(r.Context(), `SELECT COUNT(*) FROM ip_blacklist`).Scan(&total)
	httputil.WriteOK(w, map[string]any{"list": list, "total": total, "page": page, "size": size})
}

func (h *IPBlacklistHandler) block(w http.ResponseWriter, r *http.Request, operatorID int64) {
	var req ipBlacklistRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid json")
		return
	}
	ip, ok := normalizeBlacklistIP(req.IP)
	if !ok {
		httputil.WriteError(w, http.StatusBadRequest, "invalid ip")
		return
	}
	expiresAt, err := parseBlacklistExpiry(req.ExpiresAt)
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid expires_at, use RFC3339")
		return
	}
	if !expiresAt.IsZero() && !expiresAt.After(time.Now()) {
		httputil.WriteError(w, http.StatusBadRequest, "expires_at must be in the future")
		return
	}
	if len(req.Reason) > 200 {
		httputil.WriteError(w, http.StatusBadRequest, "reason too long")
		return
	}
	// 先写拦截缓存再落库；落库失败回滚，避免"列表里有、实际没拦"的假安全状态。
	store := auth.EnsureIPBlockStore()
	if store == nil {
		h.admin.recordAuditAs(r, operatorID, "", "security", "IP_BLACKLIST_ADD", "ip_blacklist", ip, 0, "封禁 IP 失败", auditDetail(map[string]any{"error": "no store"}))
		httputil.WriteError(w, http.StatusInternalServerError, "黑名单存储不可用")
		return
	}
	if err := store.Block(r.Context(), ip, req.Reason, expiresAt); err != nil {
		h.admin.recordAuditAs(r, operatorID, "", "security", "IP_BLACKLIST_ADD", "ip_blacklist", ip, 0, "封禁 IP 失败", auditDetail(map[string]any{"error": err.Error()}))
		httputil.WriteError(w, http.StatusInternalServerError, "封禁失败")
		return
	}
	err = h.admin.svc.repo.UpsertIPBlacklist(r.Context(), ip, req.Reason, nullTime(expiresAt), operatorID)
	if err != nil {
		_ = store.Unblock(r.Context(), ip)
		h.admin.recordAuditAs(r, operatorID, "", "security", "IP_BLACKLIST_ADD", "ip_blacklist", ip, 0, "封禁 IP 落库失败", auditDetail(map[string]any{"error": err.Error()}))
		httputil.WriteError(w, http.StatusInternalServerError, "封禁失败")
		return
	}
	h.admin.recordAuditAs(r, operatorID, "", "security", "IP_BLACKLIST_ADD", "ip_blacklist", ip, 1, "封禁 IP",
		auditDetail(map[string]any{"ip": ip, "reason": req.Reason, "expires_at": req.ExpiresAt}))
	httputil.WriteOK(w, map[string]any{"ip": ip, "reason": req.Reason, "expires_at": req.ExpiresAt})
}

func (h *IPBlacklistHandler) unblock(w http.ResponseWriter, r *http.Request, operatorID int64) {
	ip := strings.TrimSpace(r.URL.Query().Get("ip"))
	if ip == "" {
		var req ipBlacklistRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err == nil {
			ip = req.IP
		}
	}
	ip, ok := normalizeBlacklistIP(ip)
	if !ok {
		httputil.WriteError(w, http.StatusBadRequest, "invalid ip")
		return
	}
	if store := auth.CurrentIPBlockStore(); store != nil {
		if err := store.Unblock(r.Context(), ip); err != nil {
			h.admin.recordAuditAs(r, operatorID, "", "security", "IP_BLACKLIST_REMOVE", "ip_blacklist", ip, 0, "解封 IP 失败", auditDetail(map[string]any{"error": err.Error()}))
			httputil.WriteError(w, http.StatusInternalServerError, "解封失败")
			return
		}
	}
	affected, err := h.admin.svc.repo.DeleteIPBlacklist(r.Context(), ip)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "解封失败")
		return
	}
	h.admin.recordAuditAs(r, operatorID, "", "security", "IP_BLACKLIST_REMOVE", "ip_blacklist", ip, 1, "解封 IP",
		auditDetail(map[string]any{"ip": ip, "deleted": affected}))
	httputil.WriteOK(w, map[string]any{"ip": ip, "deleted": affected})
}

// nullTime 把零值时间写成 SQL NULL（永久封禁）。
func nullTime(t time.Time) interface{} {
	if t.IsZero() {
		return nil
	}
	return t
}
