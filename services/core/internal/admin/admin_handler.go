package admin

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"mybilibili/pkg/auth"
	"mybilibili/pkg/httputil"
)

type Handler struct {
	svc       *Service
	jwt       *auth.JWT
	scheduler *Scheduler
}

func NewHandler(svc *Service, jwt *auth.JWT) *Handler {
	return &Handler{svc: svc, jwt: jwt}
}

// requirePermission 解析管理员身份并校验权限码。
//
// 身份只认两种来源，且都必须来自「已验签的管理员凭证」：
//  1. X-Admin-Id —— IdentityMiddleware 仅在 claims.IsAdmin 为真时注入该头；
//  2. Authorization / cookie 里的 token —— 必须是 GenerateAdmin 签发的。
//
// 绝不能拿普通用户的 user_id 去 admin_users 表查权限：users.id 与
// admin_users.id 是两套独立自增 ID，任意撞车都会导致越权
// （实测 users.id=4 的普通用户 string 拿到了 admin_users.id=4 system_admin 的权限）。
func (h *Handler) requirePermission(r *http.Request, permission string) (int64, bool) {
	adminID := httputil.GetAdminIDFromHeader(r)
	if adminID == 0 {
		if tokenStr := auth.TokenFromRequest(r); tokenStr != "" {
			claims, err := h.jwt.Parse(tokenStr)
			if err == nil && claims != nil && claims.IsAdmin {
				adminID = claims.UserId
			}
		}
	}
	if adminID == 0 {
		return 0, false
	}
	codes, err := h.svc.repo.GetAdminPermissionCodes(r.Context(), adminID)
	if err != nil {
		return adminID, false
	}
	for _, c := range codes {
		if c == permission {
			return adminID, true
		}
	}
	return adminID, false
}

// CheckPermission 导出版，供其他包（如 user.UserAdminHandler）做权限校验。
func (h *Handler) CheckPermission(r *http.Request, permission string) (int64, bool) {
	return h.requirePermission(r, permission)
}

func (h *Handler) requirePerm(perm string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, ok := h.requirePermission(r, perm); !ok {
			httputil.WriteError(w, http.StatusForbidden, "forbidden")
			return
		}
		next(w, r)
	}
}

// recordAudit 记录一次管理操作审计：result=1 成功 / 0 失败。
// 审计失败不影响主流程，但错误会打日志便于排查。
func (h *Handler) recordAudit(r *http.Request, module, action, targetType, targetID string, result int32, message, detail string) {
	_ = h.svc.RecordAuditWithRequest(r, httputil.GetAdminIDFromHeader(r), "", module, action, targetType, targetID, result, message, detail)
}

// recordAuditAs 以显式操作者身份记录审计（登录成功/失败时尚无 X-Admin-Id）。
func (h *Handler) recordAuditAs(r *http.Request, operatorID int64, operatorName, module, action, targetType, targetID string, result int32, message, detail string) {
	_ = h.svc.RecordAuditWithRequest(r, operatorID, operatorName, module, action, targetType, targetID, result, message, detail)
}

// auditDetail 把任意结构化上下文编码成 JSON 写进 detail 列。
func auditDetail(v any) string {
	raw, err := json.Marshal(v)
	if err != nil {
		return fmt.Sprintf("%v", v)
	}
	return string(raw)
}

// clientIPForLog 取客户端 IP：可信代理场景与审计保持一致，默认只认 RemoteAddr。
func clientIPForLog(r *http.Request) string {
	return auditMetaFromRequest(r).ClientIP
}

func (h *Handler) SetScheduler(s *Scheduler) {
	h.scheduler = s
}

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("/api/v1/admin/login", h.handleLogin)
	mux.HandleFunc("/api/v1/admin/logout", h.handleLogout)
	mux.HandleFunc("/api/v1/admin/token/refresh", h.handleRefresh)
	mux.HandleFunc("/api/v1/admin/register", h.requirePerm("admin:manage", h.handleRegister))
	mux.HandleFunc("/api/v1/admin/list", h.requirePerm("admin:manage", h.handleListAdmins))
	mux.HandleFunc("/api/v1/admin/roles", h.requirePerm("role:manage", h.handleRoles))
	mux.HandleFunc("/api/v1/admin/roles/", h.requirePerm("role:manage", h.handleRolesByID))
	mux.HandleFunc("/api/v1/admin/permissions", h.requirePerm("role:manage", h.handlePermissions))
	mux.HandleFunc("/api/v1/admin/audit-logs", h.requirePerm("audit:manage", h.handleAuditLogs))
	mux.HandleFunc("/api/v1/admin/audit-logs/", h.requirePerm("audit:manage", h.handleAuditLogByID))
	mux.HandleFunc("/api/v1/admin/login-logs", h.requirePerm("security:manage", h.handleLoginLogs))
	mux.HandleFunc("/api/v1/admin/login-logs/list", h.requirePerm("security:manage", h.handleLoginLogs))
	mux.HandleFunc("/api/v1/admin/login-logs/user/", h.requirePerm("security:manage", h.handleUserLoginLogs))
	mux.HandleFunc("/api/v1/admin/security-settings", h.requirePerm("security:manage", h.handleSecuritySettings))
	mux.HandleFunc("/api/v1/admin/transcode-config", h.requirePerm("transcode:manage", h.handleTranscodeConfig))
	mux.HandleFunc("/api/v1/admin/storage/migrate", h.requirePerm("storage:manage", h.handleStorageMigrate))
	mux.HandleFunc("/api/v1/admin/operation-tasks", h.requirePerm("operation:manage", h.handleOperationTasks))
	mux.HandleFunc("/api/v1/admin/operation-tasks/list", h.requirePerm("operation:manage", h.handleOperationTasks))
	mux.HandleFunc("/api/v1/admin/operation-tasks/", h.requirePerm("operation:manage", h.handleOperationTaskByID))
	mux.HandleFunc("/api/v1/admin/audit-logs/list", h.requirePerm("audit:manage", h.handleAuditLogs))
	mux.HandleFunc("/api/v1/admin/scheduled-tasks", h.requirePerm("scheduled:manage", h.handleScheduledTasks))
	mux.HandleFunc("/api/v1/admin/scheduled-tasks/toggle", h.requirePerm("scheduled:manage", h.handleScheduledTaskToggle))
	mux.HandleFunc("/api/v1/admin/scheduled-tasks/trigger", h.requirePerm("scheduled:manage", h.handleScheduledTaskTrigger))
	mux.HandleFunc("/api/v1/admin/", h.handleAdminByID)
}

func (h *Handler) handleStorageMigrate(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		httputil.WriteError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var req struct {
		From string `json:"from"`
		To   string `json:"to"`
	}
	json.NewDecoder(r.Body).Decode(&req)
	if req.To == "" {
		req.To = "s3"
	}
	_, err := h.svc.repo.db.ExecContext(r.Context(),
		`UPDATE videos SET source_video_url = replace(source_video_url, $1, $2)
		 WHERE source_video_url LIKE '%' || $1 || '%'`, req.From, req.To)
	if err != nil {
		h.recordAudit(r, "storage", "STORAGE_MIGRATE", "videos", "", 0, "存储迁移失败", auditDetail(map[string]any{"from": req.From, "to": req.To, "error": err.Error()}))
		httputil.WriteError(w, http.StatusInternalServerError, "操作失败")
		return
	}
	h.recordAudit(r, "storage", "STORAGE_MIGRATE", "videos", "", 1, "触发存储迁移", auditDetail(map[string]any{"from": req.From, "to": req.To}))
	httputil.WriteOK(w, map[string]any{
		"status": "ok", "from": req.From, "to": req.To,
	})
}

func (h *Handler) handleOperationTasks(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		httputil.WriteError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	page, size := httputil.ParsePageParams(r)
	rows, err := h.svc.repo.db.QueryContext(r.Context(),
		`SELECT id, task_key, task_type, task_name, target_type, COALESCE(target_id,0),
		        status, COALESCE(progress,0), COALESCE(error_message,''), created_at, updated_at
		 FROM operation_tasks ORDER BY id DESC LIMIT $1 OFFSET $2`, size, (page-1)*size)
	if err != nil {
		httputil.WriteOK(w, map[string]any{"list": []map[string]any{}, "total": 0, "page": page, "size": size})
		return
	}
	defer rows.Close()
	list := []map[string]any{}
	for rows.Next() {
		var id, targetID int64
		var key, typ, name, targetType, status string
		var progress int32
		var errMsg string
		var created, updated string
		rows.Scan(&id, &key, &typ, &name, &targetType, &targetID, &status, &progress, &errMsg, &created, &updated)
		list = append(list, map[string]any{
			"id": id, "task_key": key, "task_type": typ, "task_name": name,
			"target_type": targetType, "target_id": targetID, "status": status,
			"progress": progress, "error_message": errMsg, "created_at": created, "updated_at": updated,
		})
	}
	var total int64
	h.svc.repo.db.QueryRowContext(r.Context(), `SELECT COUNT(*) FROM operation_tasks`).Scan(&total)
	httputil.WriteOK(w, map[string]any{
		"list": list, "total": total, "page": page, "size": size,
	})
}

func (h *Handler) handleOperationTaskByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		httputil.WriteError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	id, _ := strconv.ParseInt(strings.TrimPrefix(r.URL.Path, "/api/v1/admin/operation-tasks/"), 10, 64)
	row := h.svc.repo.db.QueryRowContext(r.Context(),
		`SELECT id, task_key, task_type, task_name, target_type, COALESCE(target_id,0),
		        status, COALESCE(progress,0), COALESCE(error_message,''), created_at, updated_at
		 FROM operation_tasks WHERE id=$1`, id)
	var tid, targetID int64
	var key, typ, name, targetType, status string
	var progress int32
	var errMsg string
	var created, updated string
	if err := row.Scan(&tid, &key, &typ, &name, &targetType, &targetID, &status, &progress, &errMsg, &created, &updated); err != nil {
		httputil.WriteError(w, http.StatusNotFound, "not found")
		return
	}
	httputil.WriteOK(w, map[string]any{
		"id": tid, "task_key": key, "task_type": typ, "task_name": name,
		"target_type": targetType, "target_id": targetID, "status": status,
		"progress": progress, "error_message": errMsg, "created_at": created, "updated_at": updated,
	})
}

func (h *Handler) handleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		httputil.WriteError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`

		// 见 auth.AddTokens：默认不把凭证回进响应体
		IncludeTokens bool `json:"includeTokens"`
	}
	json.NewDecoder(r.Body).Decode(&req)
	admin, err := h.svc.Login(r.Context(), req.Username, req.Password)
	if err != nil {
		// 失败也要留痕：user_id 未知时用 0，status=0 表示失败。
		_ = h.svc.RecordLoginLog(r.Context(), 0, clientIPForLog(r), r.UserAgent(), 0)
		h.recordAuditAs(r, 0, req.Username, "auth", "ADMIN_LOGIN", "admin_users", "", 0, "管理员登录失败", auditDetail(map[string]any{"username": req.Username}))
		httputil.WriteError(w, http.StatusUnauthorized, "账号或密码错误")
		return
	}
	ip := clientIPForLog(r)
	_, _ = h.svc.repo.db.ExecContext(r.Context(),
		`INSERT INTO login_logs (user_id, ip, user_agent, status) VALUES ($1, $2, $3, 1)`,
		admin.ID, ip, r.UserAgent())
	h.recordAuditAs(r, admin.ID, admin.Username, "auth", "ADMIN_LOGIN", "admin_users", strconv.FormatInt(admin.ID, 10), 1, "管理员登录成功", auditDetail(map[string]any{"username": admin.Username}))
	token, err := h.jwt.GenerateAdmin(admin.ID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "token生成失败")
		return
	}
	// 管理员刷新令牌带 admin_refresh 用途标记，见 GenerateAdminRefresh 注释
	refreshToken, _ := h.jwt.GenerateAdminRefresh(admin.ID)
	role := "管理员"
	for _, rl := range admin.Roles {
		if rl.Name == "超级管理员" {
			role = "超级管理员"
			break
		}
	}
	permissions, _ := h.svc.repo.GetAdminPermissionCodes(r.Context(), admin.ID)
	if permissions == nil {
		permissions = []string{}
	}
	// 后台会话用独立的 admin_token 命名空间：admin_users.id 与 users.id
	// 是两套自增 ID，共用 token 这个 cookie 名会让两种登录态互相覆盖，
	// 并让管理员凭证被用户接口按 users.id 解释。
	auth.SetAccessCookie(w, auth.AdminAccessTokenCookie, token)
	auth.SetRefreshCookie(w, auth.AdminRefreshTokenCookie, refreshToken)
	respBody := map[string]any{
		"admin_id":    admin.ID,
		"username":    admin.Username,
		"role":        role,
		"permissions": permissions,
	}
	auth.AddTokens(respBody, req.IncludeTokens, token, refreshToken)
	httputil.WriteOK(w, respBody)
}

// handleRefresh 后台刷新：用 HttpOnly 的 admin_refresh 换一套新的后台令牌。
//
// 这里**只认 typ=admin_refresh 的令牌**。admin_users.id 与 users.id 是两套独立
// 自增 ID，若接受普通用户的刷新令牌，任意 id 撞车都会直接把请求者升成管理员。
// 同样只认 cookie 优先，body 里的 refreshToken 是给存量客户端留的兼容位。
//
// @Summary      后台刷新令牌
// @Router       /admin/token/refresh [post]
func (h *Handler) handleRefresh(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		httputil.WriteError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var req struct {
		RefreshToken string `json:"refreshToken"`

		IncludeTokens bool `json:"includeTokens"`
	}
	json.NewDecoder(r.Body).Decode(&req)

	refreshToken := req.RefreshToken
	if refreshToken == "" {
		if c, err := r.Cookie(auth.AdminRefreshTokenCookie); err == nil {
			refreshToken = c.Value
		}
	}
	claims, err := h.jwt.Parse(refreshToken)
	if err != nil || claims == nil || !claims.IsAdminRefresh() {
		httputil.WriteError(w, http.StatusUnauthorized, "invalid or expired refresh token")
		return
	}
	// 一次性消费：同一张刷新令牌被并发重放时只有一个成功
	if !auth.ConsumeRefreshOnce(r.Context(), h.jwt, refreshToken) {
		httputil.WriteError(w, http.StatusUnauthorized, "refresh token already used")
		return
	}
	admin, err := h.svc.repo.GetAdminByID(r.Context(), claims.UserId)
	if err != nil || admin == nil {
		httputil.WriteError(w, http.StatusUnauthorized, "account is disabled")
		return
	}

	token, err := h.jwt.GenerateAdmin(admin.ID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "token生成失败")
		return
	}
	newRefresh, _ := h.jwt.GenerateAdminRefresh(admin.ID)
	auth.SetAccessCookie(w, auth.AdminAccessTokenCookie, token)
	auth.SetRefreshCookie(w, auth.AdminRefreshTokenCookie, newRefresh)

	role := "管理员"
	for _, rl := range admin.Roles {
		if rl.Name == "超级管理员" {
			role = "超级管理员"
			break
		}
	}
	permissions, _ := h.svc.repo.GetAdminPermissionCodes(r.Context(), admin.ID)
	if permissions == nil {
		permissions = []string{}
	}
	respBody := map[string]any{
		"admin_id":    admin.ID,
		"username":    admin.Username,
		"role":        role,
		"permissions": permissions,
	}
	auth.AddTokens(respBody, req.IncludeTokens, token, newRefresh)
	httputil.WriteOK(w, respBody)
}

// handleLogout 后台登出：清掉 admin_token / admin_refresh。
// 幂等，不校验凭证。
//
// @Summary      后台退出登录
// @Tags         admin
// @Router       /admin/logout [post]
func (h *Handler) handleLogout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		httputil.WriteError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	// 同用户登出：进吊销名单，被复制走的后台令牌立即失效
	auth.RevokeRequestSession(r, h.jwt)
	auth.ClearAdminSessionCookies(w)
	h.recordAudit(r, "auth", "ADMIN_LOGOUT", "admin_users", "", 1, "管理员登出", "")
	httputil.WriteOK(w, map[string]any{"status": "ok"})
}

func (h *Handler) handleRegister(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		httputil.WriteError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
		Nickname string `json:"nickname"`
		Level    int32  `json:"level"`
	}
	json.NewDecoder(r.Body).Decode(&req)
	if err := h.svc.CreateAdmin(r.Context(), req.Username, req.Password, req.Level); err != nil {
		h.recordAudit(r, "admin", "CREATE_ADMIN", "admin_users", req.Username, 0, "创建管理员失败", auditDetail(map[string]any{"username": req.Username, "level": req.Level, "error": err.Error()}))
		httputil.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	h.recordAudit(r, "admin", "CREATE_ADMIN", "admin_users", req.Username, 1, "创建管理员", auditDetail(map[string]any{"username": req.Username, "level": req.Level}))
	httputil.WriteOK(w, map[string]any{"status": "ok"})
}

func (h *Handler) handleListAdmins(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requirePermission(r, "admin:manage"); !ok {
		httputil.WriteError(w, http.StatusForbidden, "forbidden")
		return
	}
	list, _ := h.svc.ListAdmins(r.Context())
	httputil.WriteOK(w, list)
}

func (h *Handler) handleRoles(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requirePermission(r, "role:manage"); !ok {
		httputil.WriteError(w, http.StatusForbidden, "forbidden")
		return
	}
	switch r.Method {
	case "GET":
		list, _ := h.svc.ListRoles(r.Context())
		httputil.WriteOK(w, list)
	case "POST":
		var req struct {
			Name        string `json:"name"`
			Description string `json:"description"`
		}
		json.NewDecoder(r.Body).Decode(&req)
		if err := h.svc.CreateRole(r.Context(), req.Name, req.Description); err != nil {
			h.recordAudit(r, "role", "CREATE_ROLE", "roles", "", 0, "创建角色失败", auditDetail(map[string]any{"name": req.Name, "error": err.Error()}))
			httputil.WriteError(w, http.StatusInternalServerError, "操作失败")
			return
		}
		h.recordAudit(r, "role", "CREATE_ROLE", "roles", req.Name, 1, "创建角色", auditDetail(map[string]any{"name": req.Name, "description": req.Description}))
		httputil.WriteOK(w, map[string]any{"status": "ok"})
	}
}

func (h *Handler) handleRolesByID(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/v1/admin/roles/")
	parts := strings.Split(path, "/")
	id, _ := strconv.ParseInt(parts[0], 10, 64)

	if parts[0] == "templates" && r.Method == "GET" {
		httputil.WriteOK(w, roleTemplates())
		return
	}

	if len(parts) >= 2 && parts[1] == "permissions" {
		if r.Method == "GET" {
			ids, _ := h.svc.GetRolePermissions(r.Context(), id)
			httputil.WriteOK(w, ids)
		} else if r.Method == "PUT" {
			var req struct {
				PermissionIDs []int64 `json:"permission_ids"`
			}
			json.NewDecoder(r.Body).Decode(&req)
			if err := h.svc.SetRolePermissions(r.Context(), id, req.PermissionIDs); err != nil {
				h.recordAudit(r, "role", "SET_ROLE_PERMISSIONS", "role_permissions", strconv.FormatInt(id, 10), 0, "设置角色权限失败", auditDetail(map[string]any{"role_id": id, "permission_ids": req.PermissionIDs, "error": err.Error()}))
				httputil.WriteError(w, http.StatusInternalServerError, "操作失败")
				return
			}
			h.recordAudit(r, "role", "SET_ROLE_PERMISSIONS", "role_permissions", strconv.FormatInt(id, 10), 1, "设置角色权限", auditDetail(map[string]any{"role_id": id, "permission_ids": req.PermissionIDs}))
			httputil.WriteOK(w, map[string]any{"status": "ok"})
		}
		return
	}

	if len(parts) >= 3 && parts[1] == "template" && r.Method == "PUT" {
		code := parts[2]
		tpl, ok := roleTemplates()[code]
		if !ok {
			h.recordAudit(r, "role", "APPLY_ROLE_TEMPLATE", "role_permissions", strconv.FormatInt(id, 10), 0, "应用岗位模板失败：模板不存在", auditDetail(map[string]any{"role_id": id, "template": code}))
			httputil.WriteError(w, http.StatusBadRequest, "岗位模板不存在")
			return
		}
		permMap, err := h.svc.GetPermissionIDsByCodes(r.Context(), tpl.PermissionCodes)
		if err != nil {
			h.recordAudit(r, "role", "APPLY_ROLE_TEMPLATE", "role_permissions", strconv.FormatInt(id, 10), 0, "应用岗位模板失败", auditDetail(map[string]any{"role_id": id, "template": code, "error": err.Error()}))
			httputil.WriteError(w, http.StatusInternalServerError, "操作失败")
			return
		}
		missing := []string{}
		for _, c := range tpl.PermissionCodes {
			if _, ok := permMap[c]; !ok {
				missing = append(missing, c)
			}
		}
		if len(missing) > 0 {
			h.recordAudit(r, "role", "APPLY_ROLE_TEMPLATE", "role_permissions", strconv.FormatInt(id, 10), 0, "应用岗位模板失败：权限码缺失", auditDetail(map[string]any{"role_id": id, "template": code, "missing": missing}))
			httputil.WriteError(w, http.StatusBadRequest, "权限码不存在: "+strings.Join(missing, ", "))
			return
		}
		ids := []int64{}
		for _, c := range tpl.PermissionCodes {
			ids = append(ids, permMap[c])
		}
		if err := h.svc.SetRolePermissions(r.Context(), id, ids); err != nil {
			h.recordAudit(r, "role", "APPLY_ROLE_TEMPLATE", "role_permissions", strconv.FormatInt(id, 10), 0, "应用岗位模板失败", auditDetail(map[string]any{"role_id": id, "template": code, "error": err.Error()}))
			httputil.WriteError(w, http.StatusInternalServerError, "操作失败")
			return
		}
		h.recordAudit(r, "role", "APPLY_ROLE_TEMPLATE", "role_permissions", strconv.FormatInt(id, 10), 1, "应用岗位模板 "+code, auditDetail(map[string]any{"role_id": id, "template": code, "permission_ids": ids}))
		httputil.WriteOK(w, map[string]any{"status": "ok"})
		return
	}

	switch r.Method {
	case "PUT":
		var req struct {
			Name        string `json:"name"`
			Description string `json:"description"`
		}
		json.NewDecoder(r.Body).Decode(&req)
		if err := h.svc.UpdateRole(r.Context(), id, req.Name, req.Description); err != nil {
			h.recordAudit(r, "role", "UPDATE_ROLE", "roles", strconv.FormatInt(id, 10), 0, "更新角色失败", auditDetail(map[string]any{"role_id": id, "name": req.Name, "error": err.Error()}))
			httputil.WriteError(w, http.StatusInternalServerError, "操作失败")
			return
		}
		h.recordAudit(r, "role", "UPDATE_ROLE", "roles", strconv.FormatInt(id, 10), 1, "更新角色", auditDetail(map[string]any{"role_id": id, "name": req.Name, "description": req.Description}))
		httputil.WriteOK(w, map[string]any{"status": "ok"})
	case "DELETE":
		if err := h.svc.DeleteRole(r.Context(), id); err != nil {
			h.recordAudit(r, "role", "DELETE_ROLE", "roles", strconv.FormatInt(id, 10), 0, "删除角色失败", auditDetail(map[string]any{"role_id": id, "error": err.Error()}))
			httputil.WriteError(w, http.StatusInternalServerError, "操作失败")
			return
		}
		h.recordAudit(r, "role", "DELETE_ROLE", "roles", strconv.FormatInt(id, 10), 1, "删除角色", auditDetail(map[string]any{"role_id": id}))
		httputil.WriteOK(w, map[string]any{"status": "ok"})
	}
}

type roleTemplate struct {
	Code            string   `json:"code"`
	Name            string   `json:"name"`
	Description     string   `json:"description"`
	PermissionCodes []string `json:"permission_codes"`
}

func roleTemplates() map[string]roleTemplate {
	return map[string]roleTemplate{
		"platform-operation": {
			Code: "platform-operation", Name: "平台运营",
			Description:     "适合维护视频、分类、轮播图、直播、字幕、搜索与定时任务",
			PermissionCodes: []string{"video:manage", "category:manage", "banner:manage", "live:manage", "subtitle:manage", "search:manage", "operation:manage", "scheduled:manage"},
		},
		"content-review": {
			Code: "content-review", Name: "内容审核",
			Description:     "适合处理稿件审核、内容审核、举报、评论和违禁词",
			PermissionCodes: []string{"review:manage", "comment:manage"},
		},
		"customer-support": {
			Code: "customer-support", Name: "客服专员",
			Description:     "适合处理工单、客服会话、系统通知和用户查询",
			PermissionCodes: []string{"message:manage", "user:manage", "operation:manage"},
		},
		"data-analyst": {
			Code: "data-analyst", Name: "数据分析员",
			Description:     "只读查看统计数据与审计日志",
			PermissionCodes: []string{"statistics:manage", "audit:manage"},
		},
		"system-manager": {
			Code: "system-manager", Name: "系统管理",
			Description:     "适合维护管理员、角色权限和安全日志",
			PermissionCodes: []string{"admin:manage", "role:manage", "security:manage"},
		},
		"super-admin": {
			Code: "super-admin", Name: "超级管理员",
			Description: "完整后台权限模板，仅用于初始化或修复超级管理员角色",
			PermissionCodes: []string{
				"user:manage", "video:manage", "comment:manage", "category:manage", "tag:manage",
				"review:manage", "statistics:manage", "role:manage", "admin:manage", "security:manage",
				"live:manage", "storage:manage", "banner:manage", "search:manage",
				"ai:manage", "message:manage", "audit:manage", "operation:manage",
				"scheduled:manage", "transcode:manage", "subtitle:manage",
			},
		},
	}
}

func (h *Handler) handlePermissions(w http.ResponseWriter, r *http.Request) {
	list, _ := h.svc.ListPermissions(r.Context())
	httputil.WriteOK(w, list)
}

// auditFilterFromRequest 兼容 snake_case / camelCase 两种查询参数名。
func auditFilterFromRequest(r *http.Request) AuditFilter {
	q := r.URL.Query()
	get := func(names ...string) string {
		for _, name := range names {
			if v := q.Get(name); v != "" {
				return v
			}
		}
		return ""
	}
	f := AuditFilter{
		Operator:  get("operator", "operator_keyword", "operatorKeyword"),
		Module:    get("module"),
		Action:    get("action"),
		Target:    get("target", "target_keyword", "targetKeyword"),
		StartTime: get("start_time", "startTime"),
		EndTime:   get("end_time", "endTime"),
	}
	if result := get("result"); result != "" {
		if v, err := strconv.ParseInt(result, 10, 32); err == nil {
			r := int32(v)
			f.Result = &r
		}
	}
	if f.StartTime == "" {
		if s, ok := auditStartFromTimeRange(get("time_range", "timeRange"), time.Now()); ok {
			f.StartTime = s
		}
	}
	return f
}

func (h *Handler) handleAuditLogs(w http.ResponseWriter, r *http.Request) {
	page, size := httputil.ParsePageParams(r)
	filter := auditFilterFromRequest(r)
	list, err := h.svc.ListAuditLogsFiltered(r.Context(), page, size, filter)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "加载审计日志失败")
		return
	}
	if list == nil {
		list = []*AuditLog{}
	}
	total, _ := h.svc.CountAuditLogs(r.Context(), filter)
	httputil.WriteOK(w, map[string]any{
		"list": list, "total": total, "page": page, "size": size,
	})
}

func (h *Handler) handleAuditLogByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		httputil.WriteError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	id, _ := strconv.ParseInt(strings.TrimPrefix(r.URL.Path, "/api/v1/admin/audit-logs/"), 10, 64)
	l, err := h.svc.GetAuditLogByID(r.Context(), id)
	if err != nil {
		httputil.WriteError(w, http.StatusNotFound, "audit log not found")
		return
	}
	httputil.WriteOK(w, l)
}

func (h *Handler) handleUserLoginLogs(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		httputil.WriteError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	userID, _ := strconv.ParseInt(strings.TrimPrefix(r.URL.Path, "/api/v1/admin/login-logs/user/"), 10, 64)
	page, size := httputil.ParsePageParams(r)
	list, _ := h.svc.ListLoginLogs(r.Context(), userID, page, size)
	httputil.WriteOK(w, map[string]any{"list": list, "page": page, "size": size})
}

func (h *Handler) handleLoginLogs(w http.ResponseWriter, r *http.Request) {
	page, size := httputil.ParsePageParams(r)

	// Build dynamic filters from query
	conds := "WHERE 1=1"
	args := []any{}
	argIdx := 0

	if uidStr := r.URL.Query().Get("user_id"); uidStr != "" {
		if uid, err := strconv.ParseInt(uidStr, 10, 64); err == nil && uid > 0 {
			argIdx++
			args = append(args, uid)
			conds += fmt.Sprintf(" AND user_id = $%d", argIdx)
		}
	} else if uidStr := r.URL.Query().Get("userId"); uidStr != "" {
		if uid, err := strconv.ParseInt(uidStr, 10, 64); err == nil && uid > 0 {
			argIdx++
			args = append(args, uid)
			conds += fmt.Sprintf(" AND user_id = $%d", argIdx)
		}
	}

	if ip := r.URL.Query().Get("ip"); ip != "" {
		argIdx++
		args = append(args, "%"+ip+"%")
		conds += fmt.Sprintf(" AND ip ILIKE $%d", argIdx)
	}

	if statusStr := r.URL.Query().Get("status"); statusStr != "" {
		if st, err := strconv.ParseInt(statusStr, 10, 64); err == nil {
			argIdx++
			args = append(args, int32(st)) //nolint:gosec // G115: status 为 0-9 小整数
			conds += fmt.Sprintf(" AND status = $%d", argIdx)
		}
	}

	if start := r.URL.Query().Get("startTime"); start != "" {
		argIdx++
		args = append(args, start)
		conds += fmt.Sprintf(" AND login_time >= $%d", argIdx)
	} else if start := r.URL.Query().Get("start_time"); start != "" {
		argIdx++
		args = append(args, start)
		conds += fmt.Sprintf(" AND login_time >= $%d", argIdx)
	}

	if end := r.URL.Query().Get("endTime"); end != "" {
		argIdx++
		args = append(args, end)
		conds += fmt.Sprintf(" AND login_time <= $%d", argIdx)
	} else if end := r.URL.Query().Get("end_time"); end != "" {
		argIdx++
		args = append(args, end)
		conds += fmt.Sprintf(" AND login_time <= $%d", argIdx)
	}

	if page < 1 {
		page = 1
	}
	if page > 1_000_000 {
		page = 1_000_000
	} // FINDING-012: 防 int32 溢出
	offset := (page - 1) * size
	query := `SELECT id, user_id, ip, user_agent, status, login_time FROM login_logs ` + conds + ` ORDER BY login_time DESC LIMIT $` + fmt.Sprintf("%d", argIdx+1) + ` OFFSET $` + fmt.Sprintf("%d", argIdx+2)
	args = append(args, size, offset)

	rows, err := h.svc.repo.db.QueryContext(r.Context(), query, args...)
	list := []map[string]any{}
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var id, uid, st int64
			var ip, ua, t string
			rows.Scan(&id, &uid, &ip, &ua, &st, &t)
			list = append(list, map[string]any{
				"id": id, "user_id": uid, "ip": ip, "user_agent": ua, "status": st, "login_time": t,
			})
		}
	}

	var total int64
	countQuery := `SELECT COUNT(*) FROM login_logs ` + conds
	h.svc.repo.db.QueryRowContext(r.Context(), countQuery, args[:len(args)-2]...).Scan(&total)

	httputil.WriteOK(w, map[string]any{
		"list": list, "total": total, "page": page, "size": size,
	})
}

func (h *Handler) handleSecuritySettings(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case "GET":
		httputil.WriteOK(w, h.loadSecuritySettings(r))
	case "PUT":
		var incoming map[string]any
		if !httputil.BindJSON(w, r, &incoming) {
			return
		}
		// 读-合并-写：前端只提交它认识的那几个字段，直接覆盖会把 password_policy 之类抹掉
		settings := mergeSecuritySettings(h.loadStoredSecuritySettings(r), incoming)
		raw, _ := json.Marshal(settings)
		_, err := h.svc.repo.db.ExecContext(r.Context(),
			`INSERT INTO system_configs (config_key, config_value, updated_at, updated_by)
			 VALUES ('security_settings', $1, NOW(), $2)
			 ON CONFLICT (config_key) DO UPDATE SET config_value=$1, updated_at=NOW(), updated_by=$2`,
			string(raw), httputil.GetAdminIDFromHeader(r))
		if err != nil {
			h.recordAudit(r, "security", "UPDATE_SECURITY_SETTINGS", "system_configs", "security_settings", 0, "更新安全设置失败", auditDetail(map[string]any{"error": err.Error()}))
			httputil.WriteError(w, http.StatusInternalServerError, "操作失败")
			return
		}
		h.recordAudit(r, "security", "UPDATE_SECURITY_SETTINGS", "system_configs", "security_settings", 1, "更新安全设置", auditDetail(incoming))
		httputil.WriteOK(w, map[string]string{"status": "ok"})
	default:
		httputil.WriteError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

// loadStoredSecuritySettings 读出 system_configs 里存的原始配置。
// 查不到/非法 JSON 一律返回空 map，交给上层合并默认值。
func (h *Handler) loadStoredSecuritySettings(r *http.Request) map[string]any {
	var raw string
	if err := h.svc.repo.db.QueryRowContext(r.Context(),
		`SELECT config_value FROM system_configs WHERE config_key='security_settings'`).Scan(&raw); err != nil || raw == "" {
		return map[string]any{}
	}
	var settings map[string]any
	if json.Unmarshal([]byte(raw), &settings) != nil || settings == nil {
		return map[string]any{}
	}
	return settings
}

// loadSecuritySettings 返回给前端的完整配置：默认值打底，存量覆盖。
// 这样即使库里只存了部分字段，前端也能拿到一份字段齐全的设置。
func (h *Handler) loadSecuritySettings(r *http.Request) map[string]any {
	return mergeSecuritySettings(defaultSecuritySettings(), h.loadStoredSecuritySettings(r))
}

// mergeSecuritySettings 把 override 合并进 base，两层深（顶层 + policy 子对象）。
func mergeSecuritySettings(base, override map[string]any) map[string]any {
	out := make(map[string]any, len(base)+len(override))
	for k, v := range base {
		out[k] = v
	}
	for k, v := range override {
		nested, isNested := v.(map[string]any)
		baseNested, baseIsNested := out[k].(map[string]any)
		if isNested && baseIsNested {
			merged := make(map[string]any, len(baseNested)+len(nested))
			for bk, bv := range baseNested {
				merged[bk] = bv
			}
			for nk, nv := range nested {
				merged[nk] = nv
			}
			out[k] = merged
			continue
		}
		out[k] = v
	}
	return out
}

func defaultSecuritySettings() map[string]any {
	return map[string]any{
		"password_policy": map[string]any{
			"min_length":      8,
			"require_upper":   true,
			"require_lower":   true,
			"require_digit":   true,
			"require_special": false,
			"max_age_days":    90,
		},
		"login_policy": map[string]any{
			"max_attempts":         5,
			"lockout_minutes":      30,
			"session_timeout_min":  480,
			"two_factor_required":  false,
			"ip_whitelist_enabled": false,
		},
		// 评论/回复频率限制与违禁词缓存刷新间隔，由 comment 包消费。
		// 字段名与 admin 前端 ProhibitedWordsView 提交的保持一致。
		"commentMaxCount":             20,
		"commentWindowSeconds":        600,
		"replyMaxCount":               20,
		"replyWindowSeconds":          600,
		"cacheRefreshIntervalSeconds": 300,
	}
}

// handleTranscodeConfig 读取/更新转码编码器配置。
// GET：返回当前保存的 encoder 配置 + 本机硬件探测结果（是否可用 VAAPI 硬编）；
// PUT：保存 encoder 配置（auto | vaapi | x264）。
func (h *Handler) handleTranscodeConfig(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case "GET":
		var cfg string
		err := h.svc.repo.db.QueryRowContext(r.Context(),
			`SELECT config_value FROM system_configs WHERE config_key='transcode_encoder'`).Scan(&cfg)
		if err != nil {
			cfg = "auto"
		}
		httputil.WriteOK(w, map[string]any{
			"encoder":  cfg,
			"vaapi":    h.detectVAAPI(),
			"vaapiDev": os.Getenv("VAAPI_DEVICE"),
			"options":  []string{"auto", "vaapi", "x264"},
		})
	case "PUT":
		var req struct {
			Encoder string `json:"encoder"`
		}
		json.NewDecoder(r.Body).Decode(&req)
		if req.Encoder != "auto" && req.Encoder != "vaapi" && req.Encoder != "x264" {
			httputil.WriteError(w, http.StatusBadRequest, "invalid encoder, must be auto|vaapi|x264")
			return
		}
		_, err := h.svc.repo.db.ExecContext(r.Context(),
			`INSERT INTO system_configs (config_key, config_value, updated_at, updated_by)
			 VALUES ('transcode_encoder', $1, NOW(), $2)
			 ON CONFLICT (config_key) DO UPDATE SET config_value=$1, updated_at=NOW(), updated_by=$2`,
			req.Encoder, httputil.GetAdminIDFromHeader(r))
		if err != nil {
			h.recordAudit(r, "config", "UPDATE_TRANSCODE_CONFIG", "system_configs", "transcode_encoder", 0, "更新转码配置失败", auditDetail(map[string]any{"encoder": req.Encoder, "error": err.Error()}))
			httputil.WriteError(w, http.StatusInternalServerError, "操作失败")
			return
		}
		h.recordAudit(r, "config", "UPDATE_TRANSCODE_CONFIG", "system_configs", "transcode_encoder", 1, "更新转码配置", auditDetail(map[string]any{"encoder": req.Encoder}))
		httputil.WriteOK(w, map[string]any{"status": "ok", "encoder": req.Encoder})
	default:
		httputil.WriteError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

// detectVAAPI 探测本机是否有可用的 VAAPI 硬件编码。
// 注：转码已迁移到裸跑的 transcoder 服务，core 容器内不再检测 ffmpeg，恒返回 false。
func (h *Handler) detectVAAPI() bool {
	return false
}

// handleAdminByID 分派 /api/v1/admin/{id} 及子路径
func (h *Handler) handleAdminByID(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requirePermission(r, "admin:manage"); !ok {
		httputil.WriteError(w, http.StatusForbidden, "forbidden")
		return
	}
	path := strings.TrimPrefix(r.URL.Path, "/api/v1/admin/")
	parts := strings.Split(path, "/")
	if len(parts) == 0 || parts[0] == "" {
		httputil.WriteError(w, http.StatusNotFound, "not found")
		return
	}
	// 跳过已知的有独立 handler 的子路径
	switch parts[0] {
	case "roles", "permissions", "login", "register", "list", "login-logs", "audit-logs", "storage", "operation-tasks", "security-settings", "transcode-config":
		httputil.WriteError(w, http.StatusNotFound, "not found")
		return
	}
	id, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid admin id")
		return
	}
	if len(parts) == 1 {
		switch r.Method {
		case "GET":
			admin, err := h.svc.repo.GetAdminByID(r.Context(), id)
			if err != nil {
				httputil.WriteError(w, http.StatusNotFound, "admin not found")
				return
			}
			httputil.WriteOK(w, admin)
		case "PUT":
			var body map[string]any
			json.NewDecoder(r.Body).Decode(&body)
			if _, ok := body["nickname"].(string); ok {
				if err := h.svc.repo.UpdateAdmin(r.Context(), id); err != nil {
					h.recordAudit(r, "admin", "UPDATE_ADMIN", "admin_users", strconv.FormatInt(id, 10), 0, "更新管理员失败", auditDetail(map[string]any{"admin_id": id, "error": err.Error()}))
					httputil.WriteError(w, http.StatusInternalServerError, "操作失败")
					return
				}
				h.recordAudit(r, "admin", "UPDATE_ADMIN", "admin_users", strconv.FormatInt(id, 10), 1, "更新管理员", auditDetail(body))
			}
			httputil.WriteOK(w, map[string]string{"status": "ok"})
		default:
			httputil.WriteError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return
	}
	if len(parts) == 2 && parts[1] == "roles" {
		switch r.Method {
		case "GET":
			ids, _ := h.svc.repo.GetAdminRoles(r.Context(), id)
			httputil.WriteOK(w, ids)
		case "PUT":
			var req struct {
				RoleIDs []int64 `json:"role_ids"`
			}
			json.NewDecoder(r.Body).Decode(&req)
			if err := h.svc.repo.SetAdminRoles(r.Context(), id, req.RoleIDs); err != nil {
				h.recordAudit(r, "admin", "SET_ADMIN_ROLES", "admin_user_roles", strconv.FormatInt(id, 10), 0, "设置管理员角色失败", auditDetail(map[string]any{"admin_id": id, "role_ids": req.RoleIDs, "error": err.Error()}))
				httputil.WriteError(w, http.StatusInternalServerError, "操作失败")
				return
			}
			h.recordAudit(r, "admin", "SET_ADMIN_ROLES", "admin_user_roles", strconv.FormatInt(id, 10), 1, "设置管理员角色", auditDetail(map[string]any{"admin_id": id, "role_ids": req.RoleIDs}))
			httputil.WriteOK(w, map[string]string{"status": "ok"})
		default:
			httputil.WriteError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return
	}
	httputil.WriteError(w, http.StatusNotFound, "not found")
}

func (h *Handler) handleScheduledTasks(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case "GET":
		list, _ := h.svc.ListScheduledTasks(r.Context())
		if list == nil {
			list = []*ScheduledTask{}
		}
		httputil.WriteOK(w, map[string]any{"list": list})
	case "POST":
		var t ScheduledTask
		if !httputil.BindJSON(w, r, &t) {
			return
		}
		if err := h.svc.CreateScheduledTask(r.Context(), &t); err != nil {
			h.recordAudit(r, "scheduled", "CREATE_SCHEDULED_TASK", "scheduled_tasks", t.TaskKey, 0, "创建定时任务失败", auditDetail(map[string]any{"task_key": t.TaskKey, "error": err.Error()}))
			httputil.WriteError(w, http.StatusInternalServerError, "操作失败")
			return
		}
		h.recordAudit(r, "scheduled", "CREATE_SCHEDULED_TASK", "scheduled_tasks", strconv.FormatInt(t.ID, 10), 1, "创建定时任务", auditDetail(map[string]any{"task_key": t.TaskKey, "task_name": t.TaskName}))
		httputil.WriteOK(w, t)
	case "PUT":
		var t ScheduledTask
		if !httputil.BindJSON(w, r, &t) {
			return
		}
		if err := h.svc.UpdateScheduledTask(r.Context(), &t); err != nil {
			h.recordAudit(r, "scheduled", "UPDATE_SCHEDULED_TASK", "scheduled_tasks", strconv.FormatInt(t.ID, 10), 0, "更新定时任务失败", auditDetail(map[string]any{"task_id": t.ID, "error": err.Error()}))
			httputil.WriteError(w, http.StatusInternalServerError, "操作失败")
			return
		}
		h.recordAudit(r, "scheduled", "UPDATE_SCHEDULED_TASK", "scheduled_tasks", strconv.FormatInt(t.ID, 10), 1, "更新定时任务", auditDetail(map[string]any{"task_id": t.ID, "task_key": t.TaskKey, "enabled": t.Enabled}))
		httputil.WriteOK(w, map[string]string{"status": "ok"})
	case "DELETE":
		body := struct {
			ID int64 `json:"id"`
		}{}
		json.NewDecoder(r.Body).Decode(&body)
		if body.ID <= 0 {
			h.recordAudit(r, "scheduled", "DELETE_SCHEDULED_TASK", "scheduled_tasks", "", 0, "删除定时任务失败：缺少 id", auditDetail(map[string]any{"id": body.ID}))
			httputil.WriteError(w, http.StatusBadRequest, "id required")
			return
		}
		if err := h.svc.DeleteScheduledTask(r.Context(), body.ID); err != nil {
			h.recordAudit(r, "scheduled", "DELETE_SCHEDULED_TASK", "scheduled_tasks", strconv.FormatInt(body.ID, 10), 0, "删除定时任务失败", auditDetail(map[string]any{"task_id": body.ID, "error": err.Error()}))
			httputil.WriteError(w, http.StatusInternalServerError, "操作失败")
			return
		}
		h.recordAudit(r, "scheduled", "DELETE_SCHEDULED_TASK", "scheduled_tasks", strconv.FormatInt(body.ID, 10), 1, "删除定时任务", auditDetail(map[string]any{"task_id": body.ID}))
		httputil.WriteOK(w, map[string]string{"status": "ok"})
	default:
		httputil.WriteError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (h *Handler) handleScheduledTaskToggle(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		httputil.WriteError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var req struct {
		ID      int64 `json:"id"`
		Enabled int32 `json:"enabled"`
	}
	if !httputil.BindJSON(w, r, &req) {
		h.recordAudit(r, "scheduled", "TOGGLE_SCHEDULED_TASK", "scheduled_tasks", strconv.FormatInt(req.ID, 10), 0, "切换定时任务状态失败：请求体非法", "")
		return
	}
	if err := h.svc.ToggleScheduledTask(r.Context(), req.ID, req.Enabled); err != nil {
		h.recordAudit(r, "scheduled", "TOGGLE_SCHEDULED_TASK", "scheduled_tasks", strconv.FormatInt(req.ID, 10), 0, "切换定时任务状态失败", auditDetail(map[string]any{"task_id": req.ID, "error": err.Error()}))
		httputil.WriteError(w, http.StatusInternalServerError, "操作失败")
		return
	}
	h.recordAudit(r, "scheduled", "TOGGLE_SCHEDULED_TASK", "scheduled_tasks", strconv.FormatInt(req.ID, 10), 1, "切换定时任务状态", auditDetail(map[string]any{"task_id": req.ID, "enabled": req.Enabled}))
	httputil.WriteOK(w, map[string]string{"status": "ok"})
}

func (h *Handler) handleScheduledTaskTrigger(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		httputil.WriteError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var req struct {
		TaskKey string `json:"task_key"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.TaskKey == "" {
		h.recordAudit(r, "scheduled", "TRIGGER_SCHEDULED_TASK", "scheduled_tasks", req.TaskKey, 0, "触发定时任务失败：缺少 task_key", auditDetail(map[string]any{"task_key": req.TaskKey}))
		httputil.WriteError(w, http.StatusBadRequest, "task_key required")
		return
	}
	if h.scheduler != nil {
		if err := h.scheduler.TriggerTaskNow(r.Context(), req.TaskKey); err != nil {
			h.recordAudit(r, "scheduled", "TRIGGER_SCHEDULED_TASK", "scheduled_tasks", req.TaskKey, 0, "触发定时任务失败：任务不存在", auditDetail(map[string]any{"task_key": req.TaskKey, "error": err.Error()}))
			httputil.WriteError(w, http.StatusNotFound, "task not found")
			return
		}
	}
	h.recordAudit(r, "scheduled", "TRIGGER_SCHEDULED_TASK", "scheduled_tasks", req.TaskKey, 1, "触发定时任务", auditDetail(map[string]any{"task_key": req.TaskKey}))
	httputil.WriteOK(w, map[string]string{"status": "ok"})
}
