package admin

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ---- 请求上下文提取 ----

func TestAuditMetaFromRequest_NoTrustedProxyIgnoresXFF(t *testing.T) {
	t.Setenv("TRUSTED_PROXIES", "")
	req := httptest.NewRequest("PUT", "/api/v1/admin/7?x=1", strings.NewReader("{}"))
	req.RemoteAddr = "192.0.2.10:54321"
	req.Header.Set("X-Forwarded-For", "203.0.113.9")
	req.Header.Set("User-Agent", "audit-test/1.0")

	meta := auditMetaFromRequest(req)
	assert.Equal(t, "192.0.2.10", meta.ClientIP, "XFF 不可信时必须用 RemoteAddr")
	assert.Equal(t, "audit-test/1.0", meta.UserAgent)
	assert.Equal(t, "PUT", meta.RequestMethod)
	assert.Equal(t, "/api/v1/admin/7?x=1", meta.RequestURI)
}

func TestAuditMetaFromRequest_TrustedProxyWalksXFF(t *testing.T) {
	t.Setenv("TRUSTED_PROXIES", "10.0.0.0/8, 192.0.2.10")
	req := httptest.NewRequest("POST", "/api/v1/admin/login", nil)
	req.RemoteAddr = "10.0.0.5:54321"
	req.Header.Set("X-Forwarded-For", "198.51.100.7, 10.0.0.5")

	meta := auditMetaFromRequest(req)
	assert.Equal(t, "198.51.100.7", meta.ClientIP, "可信代理链的 XFF 应跳过代理取真实客户端")
}

// ---- RecordAuditWithRequest 写入完整字段 ----

func TestRecordAuditWithRequest_WritesRequestMetaAndIdentity(t *testing.T) {
	repo, mock := newMockRepo(t)
	svc := NewService(repo)

	mock.ExpectQuery(`SELECT COALESCE\(a.username`).WithArgs(int64(7)).
		WillReturnRows(sqlmock.NewRows([]string{"operator_name", "operator_role"}).AddRow("alice", "超级管理员"))
	mock.ExpectExec(`INSERT INTO audit_logs`).WithArgs(
		int64(7), "alice", "超级管理员", "admin", "UPDATE_ADMIN", "admin_users", "7",
		"PUT", "/api/v1/admin/7", "10.1.2.3", "audit-test/1.0",
		int32(1), "更新管理员", `{"nickname":"new"}`,
	).WillReturnResult(sqlmock.NewResult(0, 1))

	req := httptest.NewRequest("PUT", "/api/v1/admin/7", nil)
	req.RemoteAddr = "10.1.2.3:1234"
	req.Header.Set("User-Agent", "audit-test/1.0")
	err := svc.RecordAuditWithRequest(req, 7, "", "admin", "UPDATE_ADMIN", "admin_users", "7",
		1, "更新管理员", `{"nickname":"new"}`)
	require.NoError(t, err)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestRecordAuditWithRequest_ExplicitNameWins(t *testing.T) {
	repo, mock := newMockRepo(t)
	svc := NewService(repo)

	mock.ExpectQuery(`SELECT COALESCE\(a.username`).WithArgs(int64(7)).
		WillReturnRows(sqlmock.NewRows([]string{"operator_name", "operator_role"}).AddRow("alice", "超级管理员"))
	mock.ExpectExec(`INSERT INTO audit_logs`).WithArgs(
		int64(7), "login-user", "超级管理员", "auth", "ADMIN_LOGIN", "admin_users", "7",
		"POST", "/api/v1/admin/login", "192.0.2.1", "", int32(1), "管理员登录成功", "detail",
	).WillReturnResult(sqlmock.NewResult(0, 1))

	req := httptest.NewRequest("POST", "/api/v1/admin/login", nil)
	require.NoError(t, svc.RecordAuditWithRequest(req, 7, "login-user", "auth", "ADMIN_LOGIN",
		"admin_users", "7", 1, "管理员登录成功", "detail"))
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestRecordAuditLegacy_StillWritesOldSignature(t *testing.T) {
	repo, mock := newMockRepo(t)
	svc := NewService(repo)

	mock.ExpectExec(`INSERT INTO audit_logs`).WithArgs(
		int64(2), "user-admin", "", "user", "UPDATE_USER_STATUS", "users", "3",
		"", "", "", "", int32(0), "更新用户状态", "",
	).WillReturnResult(sqlmock.NewResult(0, 1))

	require.NoError(t, svc.RecordAuditLegacy(context.Background(), 2, "user-admin", "user", "UPDATE_USER_STATUS",
		"users", "3", 0, "更新用户状态", ""))
	require.NoError(t, mock.ExpectationsWereMet())
}

// ---- 过滤条件：参数化、可组合 ----

func TestAuditWhere_AllFiltersParameterized(t *testing.T) {
	result := int32(0)
	f := AuditFilter{
		Operator:  "root",
		Module:    "admin",
		Action:    "UPDATE_ADMIN",
		Result:    &result,
		Target:    "roles",
		StartTime: "2026-01-01T00:00:00Z",
		EndTime:   "2026-02-01T00:00:00Z",
	}
	where, args := auditWhere(f)
	assert.Contains(t, where, "operator_name ILIKE $1")
	assert.Contains(t, where, "module = $3")
	assert.Contains(t, where, "action = $4")
	assert.Contains(t, where, "result = $5")
	assert.Contains(t, where, "target_id ILIKE $7")
	assert.Contains(t, where, "created_at >= $8")
	assert.Contains(t, where, "created_at <= $9")
	assert.Equal(t, []any{
		"%root%", "%root%", "admin", "UPDATE_ADMIN", result,
		"%roles%", "%roles%", "2026-01-01T00:00:00Z", "2026-02-01T00:00:00Z",
	}, args)
}

func TestAuditWhere_NoFilters(t *testing.T) {
	where, args := auditWhere(AuditFilter{})
	assert.Equal(t, "1=1", where)
	assert.Empty(t, args)
}

func TestAuditWhere_OperatorIDExactMatch(t *testing.T) {
	where, args := auditWhere(AuditFilter{Operator: "42"})
	assert.Contains(t, where, "operator_id = $1")
	assert.Contains(t, where, "operator_name ILIKE $2")
	assert.Equal(t, int64(42), args[0])
}

func TestListAuditLogsFiltered_UsesFiltersAndCount(t *testing.T) {
	repo, mock := newMockRepo(t)
	result := int32(1)
	f := AuditFilter{Module: "role", Action: "DELETE_ROLE", Result: &result}
	rows := sqlmock.NewRows([]string{
		"id", "operator_id", "operator_name", "operator_role", "module", "action",
		"target_type", "target_id", "request_method", "request_uri", "client_ip",
		"user_agent", "result", "message", "detail", "created_at",
	}).AddRow(1, 1, "root", "", "role", "DELETE_ROLE", "roles", "5", "DELETE",
		"/api/v1/admin/roles/5", "127.0.0.1", "UA", 1, "删除角色", "{}", time.Now())

	mock.ExpectQuery(`SELECT id, operator_id`).WithArgs("role", "DELETE_ROLE", result, int32(20), int32(20)).
		WillReturnRows(rows)
	mock.ExpectQuery(`SELECT COUNT`).WithArgs("role", "DELETE_ROLE", result).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(3))

	list, err := repo.ListAuditLogsFiltered(context.Background(), 2, 20, f)
	require.NoError(t, err)
	require.Len(t, list, 1)
	total, err := repo.CountAuditLogs(context.Background(), f)
	require.NoError(t, err)
	assert.Equal(t, int64(3), total)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestHandleAuditLogs_FiltersFromQuery(t *testing.T) {
	h, mock := newTestHandler(t)
	mux := http.NewServeMux()
	h.Register(mux)

	expectPermQuery(mock, 1, []string{"audit:manage"})
	mock.ExpectQuery(`SELECT id, operator_id`).WithArgs(
		"%root%", "%root%", "admin", "UPDATE_ADMIN", int32(0),
		"%roles%", "%roles%", "2026-01-01T00:00:00Z", "2026-02-01T00:00:00Z", int32(20), int32(0),
	).WillReturnRows(sqlmock.NewRows([]string{
		"id", "operator_id", "operator_name", "operator_role", "module", "action",
		"target_type", "target_id", "request_method", "request_uri", "client_ip",
		"user_agent", "result", "message", "detail", "created_at",
	}).AddRow(1, 1, "root", "", "admin", "UPDATE_ADMIN", "admin_users", "7", "PUT",
		"/api/v1/admin/7", "127.0.0.1", "UA", 0, "失败", "", time.Now()))
	mock.ExpectQuery(`SELECT COUNT`).WithArgs(
		"%root%", "%root%", "admin", "UPDATE_ADMIN", int32(0),
		"%roles%", "%roles%", "2026-01-01T00:00:00Z", "2026-02-01T00:00:00Z",
	).WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))

	rec := doReq(t, mux, "GET",
		"/api/v1/admin/audit-logs?operator_keyword=root&module=admin&action=UPDATE_ADMIN"+
			"&result=0&target_keyword=roles&start_time=2026-01-01T00%3A00%3A00Z&end_time=2026-02-01T00%3A00%3A00Z",
		nil, map[string]string{"X-Admin-Id": "1"})
	assert.Equal(t, 200, rec.Code)
	assert.Contains(t, rec.Body.String(), "UPDATE_ADMIN")
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestAuditFilterFromRequest_TimeRangeAndCamelCaseAliases(t *testing.T) {
	req := httptest.NewRequest("GET", "/api/v1/admin/audit-logs?operatorKeyword=root&targetKeyword=x&result=1&timeRange=7d", nil)
	f := auditFilterFromRequest(req)
	assert.Equal(t, "root", f.Operator)
	assert.Equal(t, "x", f.Target)
	require.NotNil(t, f.Result)
	assert.Equal(t, int32(1), *f.Result)
	assert.NotEmpty(t, f.StartTime, "time_range 应换算成起始时间")

	req2 := httptest.NewRequest("GET", "/api/v1/admin/audit-logs?time_range=bogus", nil)
	f2 := auditFilterFromRequest(req2)
	assert.Empty(t, f2.StartTime)
}

// ---- handler 写操作的审计覆盖 ----

func expectAuditResult(mock sqlmock.Sqlmock, module, action, targetType, targetID, message string, result int32) {
	expectAudit(mock).WithArgs(
		int64(1), "root", "超级管理员", module, action, targetType, targetID,
		sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(),
		result, message, sqlmock.AnyArg(),
	)
}

func TestHandleStorageMigrate_AuditsSuccessAndFailure(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		h, mock := newTestHandler(t)
		mux := http.NewServeMux()
		h.Register(mux)
		expectPermQuery(mock, 1, []string{"storage:manage"})
		mock.ExpectExec(`UPDATE videos SET source_video_url`).WillReturnResult(sqlmock.NewResult(0, 1))
		expectAuditResult(mock, "storage", "STORAGE_MIGRATE", "videos", "", "触发存储迁移", 1)

		rec := doReq(t, mux, "POST", "/api/v1/admin/storage/migrate",
			map[string]string{"from": "oss", "to": "s3"}, map[string]string{"X-Admin-Id": "1"})
		assert.Equal(t, 200, rec.Code)
		require.NoError(t, mock.ExpectationsWereMet())
	})
	t.Run("failure", func(t *testing.T) {
		h, mock := newTestHandler(t)
		mux := http.NewServeMux()
		h.Register(mux)
		expectPermQuery(mock, 1, []string{"storage:manage"})
		mock.ExpectExec(`UPDATE videos SET source_video_url`).WillReturnError(sqlmock.ErrCancelled)
		expectAuditResult(mock, "storage", "STORAGE_MIGRATE", "videos", "", "存储迁移失败", 0)

		rec := doReq(t, mux, "POST", "/api/v1/admin/storage/migrate",
			map[string]string{"from": "oss"}, map[string]string{"X-Admin-Id": "1"})
		assert.Equal(t, 500, rec.Code)
		require.NoError(t, mock.ExpectationsWereMet())
	})
}

func TestHandleRegister_AuditsFailure(t *testing.T) {
	h, mock := newTestHandler(t)
	mux := http.NewServeMux()
	h.Register(mux)
	expectPermQuery(mock, 1, []string{"admin:manage"})
	mock.ExpectQuery(`INSERT INTO admin_users`).WillReturnError(sqlmock.ErrCancelled)
	expectAuditResult(mock, "admin", "CREATE_ADMIN", "admin_users", "dup", "创建管理员失败", 0)

	rec := doReq(t, mux, "POST", "/api/v1/admin/register",
		map[string]string{"username": "dup", "password": "p"}, map[string]string{"X-Admin-Id": "1"})
	assert.Equal(t, 400, rec.Code)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestHandleSecuritySettings_AuditsSuccess(t *testing.T) {
	h, mock := newTestHandler(t)
	mux := http.NewServeMux()
	h.Register(mux)
	expectPermQuery(mock, 1, []string{"security:manage"})
	mock.ExpectQuery(`SELECT config_value FROM system_configs`).WillReturnRows(
		sqlmock.NewRows([]string{"config_value"}).AddRow("{}"))
	mock.ExpectExec(`INSERT INTO system_configs`).WillReturnResult(sqlmock.NewResult(0, 1))
	expectAuditResult(mock, "security", "UPDATE_SECURITY_SETTINGS", "system_configs", "security_settings", "更新安全设置", 1)

	rec := doReq(t, mux, "PUT", "/api/v1/admin/security-settings",
		map[string]any{"commentMaxCount": 3}, map[string]string{"X-Admin-Id": "1"})
	assert.Equal(t, 200, rec.Code)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestHandleScheduledTaskToggle_AuditsSuccess(t *testing.T) {
	h, mock := newTestHandler(t)
	mux := http.NewServeMux()
	h.Register(mux)
	expectPermQuery(mock, 1, []string{"scheduled:manage"})
	mock.ExpectExec(`UPDATE scheduled_tasks SET enabled`).WillReturnResult(sqlmock.NewResult(0, 1))
	expectAuditResult(mock, "scheduled", "TOGGLE_SCHEDULED_TASK", "scheduled_tasks", "9", "切换定时任务状态", 1)

	rec := doReq(t, mux, "POST", "/api/v1/admin/scheduled-tasks/toggle",
		map[string]any{"id": 9, "enabled": 1}, map[string]string{"X-Admin-Id": "1"})
	assert.Equal(t, 200, rec.Code)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestHandleLogin_AuditsFailureWithLoginLog(t *testing.T) {
	h, mock := newTestHandler(t)
	mux := http.NewServeMux()
	h.Register(mux)
	mock.ExpectQuery(`SELECT id, username, password`).WillReturnError(sqlmock.ErrCancelled)
	mock.ExpectExec(`INSERT INTO login_logs`).WithArgs(int64(0), "192.0.2.1", "", int32(0)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	// 失败登录没有 X-Admin-Id，不查身份，直接写审计。
	mock.ExpectExec(`INSERT INTO audit_logs`).WithArgs(
		int64(0), "bad-user", "", "auth", "ADMIN_LOGIN", "admin_users", "",
		"POST", "/api/v1/admin/login", "192.0.2.1", "", int32(0), "管理员登录失败", sqlmock.AnyArg(),
	).WillReturnResult(sqlmock.NewResult(0, 1))

	rec := doReq(t, mux, "POST", "/api/v1/admin/login",
		map[string]string{"username": "bad-user", "password": "wrong"}, nil)
	assert.Equal(t, 401, rec.Code)
	require.NoError(t, mock.ExpectationsWereMet())
}
