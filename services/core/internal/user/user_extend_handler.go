package user

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	stderrors "errors"
	"fmt"
	"io"
	"log"
	"math/big"
	mrand "math/rand"
	"net/http"
	"net/smtp"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"mybilibili/core/internal/twofa"
	"mybilibili/pkg/auth"
	"mybilibili/pkg/errors"
	"mybilibili/pkg/httputil"
	"mybilibili/pkg/imageutil"
	pb "mybilibili/pkg/pb"
)

type UserExtendHandler struct {
	svc   *Service
	twofa *twofaRuntime
}

// twofaRuntime 由 main 注入（配置 + store），未注入时 2FA 功能关闭。
type twofaRuntime struct {
	cfg   *twofa.Config
	store twofa.Store
}

func (h *UserExtendHandler) SetTwoFA(cfg *twofa.Config, store twofa.Store) {
	h.twofa = &twofaRuntime{cfg: cfg, store: store}
}

func NewUserExtendHandler(svc *Service) *UserExtendHandler {
	return &UserExtendHandler{svc: svc}
}

func (h *UserExtendHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("/api/v1/user/login", h.handleLogin)
	mux.HandleFunc("/api/v1/user/logout", h.handleLogout)
	mux.HandleFunc("/api/v1/user/register", h.handleRegister)
	mux.HandleFunc("/api/v1/user/me", h.handleMe)
	mux.HandleFunc("/api/v1/user/me/avatar", h.handleMeAvatar)
	mux.HandleFunc("/api/v1/user/token/refresh", h.handleRefresh)
	mux.HandleFunc("/api/v1/user/2fa/setup", h.handle2FASetup)
	mux.HandleFunc("/api/v1/user/2fa/confirm", h.handle2FAConfirm)
	mux.HandleFunc("/api/v1/user/2fa/disable", h.handle2FADisable)
	mux.HandleFunc("/api/v1/user/2fa/status", h.handle2FAStatus)
	mux.HandleFunc("/api/v1/user/", h.handleUserByID)
	mux.HandleFunc("/api/v1/user/email/code", h.handleEmailCode)
	mux.HandleFunc("/api/v1/user/email/verify", h.handleEmailVerify)
	mux.HandleFunc("/api/v1/user/batch", h.handleBatch)
	mux.HandleFunc("/api/v1/user/default-avatar", h.handleDefaultAvatar)
	mux.HandleFunc("/api/v1/user/password/forgot", h.handleForgotPassword)
	mux.HandleFunc("/api/v1/user/pinned-video", h.handlePinnedVideo)
	mux.HandleFunc("/api/v1/user/login-logs", h.handleLoginLogs)
	mux.HandleFunc("/api/v1/user/login-logs/count", h.handleLoginLogCount)
	mux.HandleFunc("/api/v1/user/privacy/", h.handlePrivacy)
	mux.HandleFunc("/api/v1/user/tags", h.handleTags)
	mux.HandleFunc("/api/v1/user/settings/message", h.handleMessageSettings)
	mux.HandleFunc("/api/v1/user/settings/creator", h.handleCreatorSettings)
	mux.HandleFunc("/api/v1/captcha/", h.handleCaptcha)
}

// setSessionCookies 下发登录态 cookie。
//
// token / refresh_token 是凭证，必须 HttpOnly——JS 读不到，XSS 就偷不走。
// 前端仍把 token 存在 localStorage 里发 Bearer，cookie 这条通道是给
// "后续不再由 JS 携带凭证"准备的，两边值一致互不冲突。
// user_info 只是展示用的昵称头像，保持可读，供 useAuth 直接渲染。
func (h *UserExtendHandler) setSessionCookies(w http.ResponseWriter, token, refreshToken string, userID int64, nickname, avatar string) {
	auth.SetAccessCookie(w, auth.UserAccessTokenCookie, token)
	auth.SetRefreshCookie(w, auth.UserRefreshTokenCookie, refreshToken)
	userJSON, _ := json.Marshal(map[string]interface{}{
		"id": userID, "nickname": nickname, "avatar": avatar,
	})
	auth.SetPlainCookie(w, auth.UserInfoCookie, url.QueryEscape(string(userJSON)))
}

// handleLogin 用户登录（用户名/密码），返回 token 与用户基本信息，
// 并把 token 同时写入 Authorization cookie（兼容 teriteri 旧版前端）。
//
// @Summary      用户登录
// @Description  用 username/password 换取 JWT token（写入 cookie + 返回 JSON）
// @Tags         user
// @Accept       json
// @Produce      json
// @Param        body  body      object         true  "登录凭证"
// @Success      200   {object}  string  "Login success with token and user info"
// @Failure      400   {string}  string  "invalid request"
// @Failure      401   {string}  string  "登录失败"
// @Router       /user/login [post]
func (h *UserExtendHandler) handleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "method not allowed", 405)
		return
	}
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
		// 见 addTokens：默认不把凭证回进响应体
		IncludeTokens bool   `json:"includeTokens"`
		CaptchaID     string `json:"captchaId"`
		CaptchaAnswer string `json:"captchaAnswer"`
		TwoFACode     string `json:"twoFactorCode"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", 400)
		return
	}
	if captchaRequired() && !h.consumeCaptcha(r.Context(), req.CaptchaID, req.CaptchaAnswer) {
		httputil.WriteError(w, http.StatusBadRequest, "invalid captcha")
		return
	}
	resp, err := h.svc.Login(r.Context(), &pb.LoginRequest{Username: req.Username, Password: req.Password})
	if err != nil {
		http.Error(w, err.Error(), 401)
		return
	}
	// 双因素认证：启用时必须提供正确的 TOTP/恢复码，否则不下发任何会话凭证。
	if !h.verify2FAOnLogin(r, resp.UserId, req.TwoFACode) {
		httputil.WriteError(w, http.StatusForbidden, "invalid or missing 2fa code")
		return
	}
	ip := r.Header.Get("X-Forwarded-For")
	if ip == "" {
		ip = r.RemoteAddr
	}
	// 每日首次登录奖励 1 硬币：在写入当天 login_logs 前先查今天是否已有登录记录
	var loginsToday int64
	_ = h.svc.repo.db.QueryRowContext(r.Context(),
		`SELECT COUNT(*) FROM login_logs WHERE user_id = $1 AND login_time >= date_trunc('day', NOW())`,
		resp.UserId).Scan(&loginsToday)
	firstLoginToday := loginsToday == 0
	_, _ = h.svc.repo.db.ExecContext(r.Context(),
		`INSERT INTO login_logs (user_id, ip, user_agent, status) VALUES ($1, $2, $3, 1)`,
		resp.UserId, ip, r.UserAgent())
	if firstLoginToday {
		_, _ = h.svc.repo.db.ExecContext(r.Context(),
			`UPDATE users SET coin_count = COALESCE(coin_count,0) + 1 WHERE id = $1`, resp.UserId)
	}
	refreshToken, _ := h.svc.jwt.GenerateRefresh(resp.UserId)
	user, _ := h.svc.repo.FindByID(r.Context(), resp.UserId)
	avatar := ""
	if user != nil {
		avatar = user.Avatar
	}
	h.setSessionCookies(w, resp.Token, refreshToken, resp.UserId, resp.Nickname, avatar)
	respBody := map[string]interface{}{
		"id":       resp.UserId,
		"nickname": resp.Nickname,
		"avatar":   avatar,
	}
	auth.AddTokens(respBody, req.IncludeTokens, resp.Token, refreshToken)
	if firstLoginToday {
		respBody["dailyCoin"] = true
	}
	httputil.WriteOK(w, respBody)
}

func (h *UserExtendHandler) handleRegister(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "method not allowed", 405)
		return
	}
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
		Nickname string `json:"nickname"`
		Email    string `json:"email"`

		IncludeTokens bool   `json:"includeTokens"`
		CaptchaID     string `json:"captchaId"`
		CaptchaAnswer string `json:"captchaAnswer"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", 400)
		return
	}
	if captchaRequired() && !h.consumeCaptcha(r.Context(), req.CaptchaID, req.CaptchaAnswer) {
		httputil.WriteError(w, http.StatusBadRequest, "invalid captcha")
		return
	}
	resp, err := h.svc.Register(r.Context(), &pb.RegisterRequest{
		Username: req.Username, Password: req.Password,
		Nickname: req.Nickname, Email: req.Email,
	})
	if err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	refreshToken, _ := h.svc.jwt.GenerateRefresh(resp.UserId)
	h.setSessionCookies(w, resp.Token, refreshToken, resp.UserId, req.Nickname, "")
	respBody := map[string]interface{}{
		"id":       resp.UserId,
		"nickname": req.Nickname,
		"avatar":   "",
	}
	auth.AddTokens(respBody, req.IncludeTokens, resp.Token, refreshToken)
	httputil.WriteOK(w, respBody)
}

// handleLogout 登出：清掉服务端下发的三枚 cookie。
// 不校验凭证——登出本来就该是幂等的，清不掉也不会泄露什么。
//
// @Summary      退出登录
// @Tags         user
// @Router       /user/logout [post]
func (h *UserExtendHandler) handleLogout(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "method not allowed", 405)
		return
	}
	// 只清 cookie 不够：被复制走的令牌照样能用到过期，
	// 这里把访问令牌写进吊销名单、刷新令牌打上已消费标记。
	auth.RevokeRequestSession(r, h.svc.jwt)
	auth.ClearUserSessionCookies(w)
	httputil.WriteOK(w, map[string]interface{}{"status": "ok"})
}

func (h *UserExtendHandler) handleRefresh(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "method not allowed", 405)
		return
	}
	var req struct {
		RefreshToken string `json:"refreshToken"`

		IncludeTokens bool `json:"includeTokens"`
	}
	json.NewDecoder(r.Body).Decode(&req)
	// 阶段 3 起前端读不到 refresh_token（HttpOnly），body 里不会有值；
	// 凭证一律走 cookie。body 仍可携带是为兼容存量客户端。
	refreshToken := req.RefreshToken
	if refreshToken == "" {
		if c, err := r.Cookie(auth.UserRefreshTokenCookie); err == nil {
			refreshToken = c.Value
		}
	}
	// 先验签并确认用途，再做一次性消费：管理员刷新令牌打到这里必须直接拒绝，
	// 而且不能先消费掉它的 jti——那张令牌是给后台刷新口用的。
	claims, err := h.svc.jwt.Parse(refreshToken)
	if err != nil || claims == nil || !claims.IsUserRefresh() {
		errors.WriteHTTPError(w, errors.ErrUnauthenticated("invalid or expired refresh token"))
		return
	}
	if !auth.ConsumeRefreshOnce(r.Context(), h.svc.jwt, refreshToken) {
		// 同一张刷新令牌被用过第二次 → 疑似被窃取后重放，拒绝并让这次作废
		errors.WriteHTTPError(w, errors.ErrUnauthenticated("refresh token already used"))
		return
	}
	userID := claims.UserId
	user, err := h.svc.repo.FindByID(r.Context(), userID)
	if err != nil || user.Status != 1 {
		errors.WriteHTTPError(w, errors.ErrUnauthenticated("account is disabled"))
		return
	}
	newToken, _ := h.svc.jwt.Generate(userID)
	newRefresh, _ := h.svc.jwt.GenerateRefresh(userID)
	h.setSessionCookies(w, newToken, newRefresh, userID, user.Nickname, user.Avatar)
	respBody := map[string]interface{}{"id": userID}
	auth.AddTokens(respBody, req.IncludeTokens, newToken, newRefresh)
	httputil.WriteOK(w, respBody)
}

func (h *UserExtendHandler) handleEmailCode(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "method not allowed", 405)
		return
	}
	var req struct {
		Email string `json:"email"`
	}
	json.NewDecoder(r.Body).Decode(&req)
	if req.Email == "" {
		http.Error(w, "email required", 400)
		return
	}
	// 邮箱验证码必须不可预测 → crypto/rand（math/rand 可被种子推算，能绕过邮箱验证）
	code := fmt.Sprintf("%06d", secureRandomInt(1000000))
	_, _ = h.svc.repo.db.ExecContext(r.Context(),
		`INSERT INTO verification_codes (identifier, code_type, code_value, expires_at)
		 VALUES ($1, 'email_code', $2, NOW() + INTERVAL '10 minutes')`,
		req.Email, code)
	sendEmail(req.Email, code)
	w.Write([]byte(`{"status":"code_sent"}`))
}

func (h *UserExtendHandler) handleEmailVerify(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "method not allowed", 405)
		return
	}
	var req struct {
		Email string `json:"email"`
		Code  string `json:"code"`
	}
	json.NewDecoder(r.Body).Decode(&req)
	if req.Email == "" || req.Code == "" {
		http.Error(w, "email and code required", 400)
		return
	}
	var id int64
	err := h.svc.repo.db.QueryRowContext(r.Context(),
		`SELECT id FROM verification_codes
		 WHERE identifier = $1 AND code_type = 'email_code' AND code_value = $2 AND used = 0
		  AND expires_at > NOW() ORDER BY expires_at DESC LIMIT 1`,
		req.Email, req.Code).Scan(&id)
	if err != nil {
		w.Write([]byte(`{"status":"failed","message":"invalid or expired code"}`))
		return
	}
	_ = h.svc.repo.MarkEmailCodeUsed(r.Context(), id)
	w.Write([]byte(`{"status":"verified"}`))
}

func (h *UserExtendHandler) handleBatch(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "method not allowed", 405)
		return
	}
	var ids []int64
	json.NewDecoder(r.Body).Decode(&ids)
	if len(ids) == 0 {
		json.NewEncoder(w).Encode([]map[string]interface{}{})
		return
	}
	placeholders := make([]string, len(ids))
	args := make([]interface{}, len(ids))
	for i, id := range ids {
		placeholders[i] = fmt.Sprintf("$%d", i+1)
		args[i] = id
	}
	rows, err := h.svc.repo.db.QueryContext(r.Context(),
		`SELECT id, username, nickname, avatar, level FROM users WHERE id IN (`+strings.Join(placeholders, ",")+`)`, args...)
	if err != nil {
		json.NewEncoder(w).Encode([]map[string]interface{}{})
		return
	}
	defer rows.Close()
	var list []map[string]interface{}
	for rows.Next() {
		var id, level int64
		var username, nickname, avatar string
		rows.Scan(&id, &username, &nickname, &avatar, &level)
		list = append(list, map[string]interface{}{
			"id": id, "username": username, "nickname": nickname, "avatar": avatar, "level": level,
		})
	}
	json.NewEncoder(w).Encode(list)
}

func (h *UserExtendHandler) handleDefaultAvatar(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "image/svg+xml")
	name := r.URL.Query().Get("name")
	initial := "U"
	if len(name) > 0 {
		initial = string(name[0])
	}
	_, _ = fmt.Fprintf(w, `<svg xmlns="http://www.w3.org/2000/svg" width="100" height="100" viewBox="0 0 100 100">
		<circle cx="50" cy="50" r="50" fill="#e0e0e0"/>
		<text x="50" y="55" text-anchor="middle" fill="#666" font-size="40">%s</text></svg>`, initial)
}

func (h *UserExtendHandler) handleForgotPassword(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "method not allowed", 405)
		return
	}
	var req struct {
		Email       string `json:"email"`
		Code        string `json:"code"`
		NewPassword string `json:"newPassword"`
	}
	if !httputil.BindJSON(w, r, &req) {
		return
	}
	if req.Email == "" || req.Code == "" || req.NewPassword == "" {
		httputil.WriteError(w, http.StatusBadRequest, "email, code and newPassword required")
		return
	}

	// 一次性邮箱验证码：校验未使用且未过期，与重置邮箱绑定。
	var codeID int64
	codeID, err := h.svc.repo.FindValidEmailCode(r.Context(), req.Email, req.Code)
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid or expired code")
		return
	}

	hash, hashErr := HashPassword(req.NewPassword)
	if hashErr != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "密码处理失败")
		return
	}
	res, err := h.svc.repo.db.ExecContext(r.Context(),
		`UPDATE users SET password = $1 WHERE email = $2`, hash, req.Email)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "reset failed")
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		httputil.WriteError(w, http.StatusNotFound, "user not found")
		return
	}
	// 验证码用后即焚（无论后续是否成功，均已消费）。
	_ = h.svc.repo.MarkEmailCodeUsed(r.Context(), codeID)
	httputil.WriteOK(w, map[string]any{"status": "ok"})
}

func (h *UserExtendHandler) handlePinnedVideo(w http.ResponseWriter, r *http.Request) {
	// GET 是公开的（看别人主页时前端也会拉），POST/DELETE 是操作自己的置顶，必须登录
	if r.Method != "GET" {
		if _, ok := httputil.RequireUser(w, r); !ok {
			return
		}
	}
	userID := httputil.GetUserIDFromHeader(r)
	w.Header().Set("Content-Type", "application/json")
	switch r.Method {
	case "POST":
		var req struct {
			VideoID int64 `json:"videoId"`
		}
		json.NewDecoder(r.Body).Decode(&req)
		if req.VideoID > 0 {
			_, _ = h.svc.repo.db.ExecContext(r.Context(),
				`UPDATE users SET pinned_video_id = $1 WHERE id = $2`, req.VideoID, userID)
		}
		httputil.WriteOK(w, map[string]interface{}{"status": "ok"})
	case "DELETE":
		_, _ = h.svc.repo.db.ExecContext(r.Context(),
			`UPDATE users SET pinned_video_id = NULL WHERE id = $1`, userID)
		httputil.WriteOK(w, map[string]interface{}{"status": "ok"})
	case "GET":
		// 支持 ?uid= 查看他人空间的置顶；不传则取自己的
		targetID := userID
		if v := r.URL.Query().Get("uid"); v != "" {
			if n, err := strconv.ParseInt(v, 10, 64); err == nil && n > 0 {
				targetID = n
			}
		}
		var videoID int64
		h.svc.repo.db.QueryRowContext(r.Context(),
			`SELECT COALESCE(pinned_video_id,0) FROM users WHERE id = $1`, targetID).Scan(&videoID)
		if videoID == 0 {
			httputil.WriteOK(w, nil)
			return
		}
		var id int64
		var title, coverURL, duration string
		var views, comments int64
		var uploadTime time.Time
		h.svc.repo.db.QueryRowContext(r.Context(),
			`SELECT id, COALESCE(title,''), COALESCE(cover_url,''), COALESCE(view_count,0),
			        COALESCE(comment_count,0), COALESCE(duration,''), COALESCE(upload_time,NOW())
			 FROM manuscripts WHERE id = $1`, videoID).
			Scan(&id, &title, &coverURL, &views, &comments, &duration, &uploadTime)
		httputil.WriteOK(w, map[string]interface{}{
			"id": id, "title": title, "coverUrl": coverURL,
			"viewCount": views, "commentCount": comments,
			"duration": duration, "date": uploadTime.Format("2006-01-02"),
		})
	}
}

func (h *UserExtendHandler) handleLoginLogs(w http.ResponseWriter, r *http.Request) {
	uid, ok := httputil.RequireUser(w, r)
	if !ok {
		return
	}
	userID := uid
	page, _ := strconv.ParseInt(r.URL.Query().Get("page"), 10, 32)
	sizeStr := r.URL.Query().Get("size")
	if sizeStr == "" {
		sizeStr = r.URL.Query().Get("page_size")
	}
	if sizeStr == "" {
		sizeStr = r.URL.Query().Get("pageSize")
	}
	size, _ := strconv.ParseInt(sizeStr, 10, 32)
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 50 {
		size = 20
	}
	if page < 1 {
		page = 1
	}
	if page > 1_000_000 {
		page = 1_000_000
	} // FINDING-012: 防 int32 溢出
	offset := (page - 1) * size
	rows, err := h.svc.repo.db.QueryContext(r.Context(),
		`SELECT id, user_id, ip, user_agent, status, login_time FROM login_logs WHERE user_id = $1 ORDER BY login_time DESC LIMIT $2 OFFSET $3`,
		userID, size, offset)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer rows.Close()
	var list []map[string]interface{}
	for rows.Next() {
		var id, uid, st int64
		var ip, ua, t string
		rows.Scan(&id, &uid, &ip, &ua, &st, &t)
		list = append(list, map[string]interface{}{
			"id": id, "user_id": uid, "ip": ip, "user_agent": ua, "status": st, "login_time": t,
		})
	}
	var total int64
	_ = h.svc.repo.db.QueryRowContext(r.Context(),
		`SELECT COUNT(*) FROM login_logs WHERE user_id = $1`, userID).Scan(&total)
	httputil.WriteOK(w, map[string]interface{}{
		"list": list, "total": total, "page": page, "size": size,
	})
}

// GET /api/v1/user/login-logs/count — 按条件计数（countUserLogs / countByCondition）
func (h *UserExtendHandler) handleLoginLogCount(w http.ResponseWriter, r *http.Request) {
	uid, ok := httputil.RequireUser(w, r)
	if !ok {
		return
	}
	userID := uid
	conds := "WHERE 1=1"
	args := []interface{}{}
	argIdx := 0

	if uidStr := r.URL.Query().Get("user_id"); uidStr != "" {
		argIdx++
		uid, _ := strconv.ParseInt(uidStr, 10, 64)
		args = append(args, uid)
		conds += fmt.Sprintf(" AND user_id = $%d", argIdx)
	} else {
		argIdx++
		args = append(args, userID)
		conds += fmt.Sprintf(" AND user_id = $%d", argIdx)
	}
	if statusStr := r.URL.Query().Get("status"); statusStr != "" {
		argIdx++
		args = append(args, statusStr)
		conds += fmt.Sprintf(" AND status = $%d", argIdx)
	}
	if start := r.URL.Query().Get("start_time"); start != "" {
		argIdx++
		args = append(args, start)
		conds += fmt.Sprintf(" AND login_time >= $%d", argIdx)
	}
	if end := r.URL.Query().Get("end_time"); end != "" {
		argIdx++
		args = append(args, end)
		conds += fmt.Sprintf(" AND login_time <= $%d", argIdx)
	}

	var total int64
	_ = h.svc.repo.db.QueryRowContext(r.Context(),
		`SELECT COUNT(*) FROM login_logs `+conds, args...).Scan(&total)
	json.NewEncoder(w).Encode(map[string]int64{"total": total})
}

func (h *UserExtendHandler) handlePrivacy(w http.ResponseWriter, r *http.Request) {
	uid, ok := httputil.RequireUser(w, r)
	if !ok {
		return
	}
	userID := uid

	// camelCase（前端 API 契约）→ 数据库列名白名单。
	// 之前直接拿请求体 key 拼进 `SET <key> = $1`，登录用户可注入任意 SQL。
	// 现在只允许白名单内的列，列表外 key 一律忽略。
	colByCamel := map[string]string{
		"publicCollection":    "public_collection",
		"publicBirthdayTags":  "public_birthday_tags",
		"publicCoinVideos":    "public_coin_videos",
		"publicLikeVideos":    "public_like_videos",
		"publicFollowingList": "public_following_list",
		"publicFollowersList": "public_followers_list",
	}

	switch r.Method {
	case "GET":
		// 显式扫描到局部变量再组装 camelCase JSON：
		// 之前 Scan 进 map 指针是错的（Scan 不支持 map），且返回 snake_case，
		// 前端按 camelCase 读永远 undefined、永远回退默认值。
		var publicCollection, publicBirthdayTags, publicCoinVideos, publicLikeVideos int
		var publicFollowingList, publicFollowersList int
		err := h.svc.repo.db.QueryRowContext(r.Context(),
			`SELECT public_collection, public_birthday_tags, public_coin_videos, public_like_videos,
			        public_following_list, public_followers_list
			 FROM user_privacy_settings WHERE user_id = $1`, userID).Scan(
			&publicCollection, &publicBirthdayTags, &publicCoinVideos, &publicLikeVideos,
			&publicFollowingList, &publicFollowersList)
		if err != nil {
			// 没设置过：默认收藏夹公开，其余不公开
			publicCollection, publicBirthdayTags, publicCoinVideos = 1, 0, 0
			publicLikeVideos, publicFollowingList, publicFollowersList = 0, 0, 0
		}
		json.NewEncoder(w).Encode(map[string]interface{}{
			"publicCollection":    publicCollection,
			"publicBirthdayTags":  publicBirthdayTags,
			"publicCoinVideos":    publicCoinVideos,
			"publicLikeVideos":    publicLikeVideos,
			"publicFollowingList": publicFollowingList,
			"publicFollowersList": publicFollowersList,
		})
	case "PUT":
		var req map[string]interface{}
		json.NewDecoder(r.Body).Decode(&req)
		_, _ = h.svc.repo.db.ExecContext(r.Context(),
			`INSERT INTO user_privacy_settings (user_id) VALUES ($1) ON CONFLICT DO NOTHING`, userID)
		// 只更新白名单内的列；col 来自上面的常量映射，不是用户输入
		for camel, v := range req {
			col, ok := colByCamel[camel]
			if !ok {
				continue
			}
			_, _ = h.svc.repo.db.ExecContext(r.Context(),
				`UPDATE user_privacy_settings SET `+col+` = $1, updated_at = NOW() WHERE user_id = $2`, v, userID)
		}
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	}
}

func (h *UserExtendHandler) handleTags(w http.ResponseWriter, r *http.Request) {
	uid, ok := httputil.RequireUser(w, r)
	if !ok {
		return
	}
	userID := uid
	switch r.Method {
	case "GET":
		rows, _ := h.svc.repo.db.QueryContext(r.Context(),
			`SELECT tag_name FROM user_tags WHERE user_id = $1`, userID)
		defer rows.Close()
		var tags []string
		for rows.Next() {
			var t string
			rows.Scan(&t)
			tags = append(tags, t)
		}
		// WriteOK 统一 {code,data,message} 信封——之前裸 Encode 数组，
		// 前端 res.data.tags 永远取不到
		httputil.WriteOK(w, tags)
	case "POST":
		tagName := r.URL.Query().Get("tagName")
		_, _ = h.svc.repo.db.ExecContext(r.Context(),
			`INSERT INTO user_tags (user_id, tag_name) VALUES ($1,$2) ON CONFLICT DO NOTHING`, userID, tagName)
		httputil.WriteOK(w, map[string]string{"status": "ok"})
	case "DELETE":
		tagName := r.URL.Query().Get("tagName")
		_, _ = h.svc.repo.db.ExecContext(r.Context(),
			`DELETE FROM user_tags WHERE user_id = $1 AND tag_name = $2`, userID, tagName)
		httputil.WriteOK(w, map[string]string{"status": "ok"})
	}
}

func (h *UserExtendHandler) handleMessageSettings(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserIDFromHeader(r)
	switch r.Method {
	case "GET":
		row := h.svc.repo.db.QueryRowContext(r.Context(),
			`SELECT private_message_notification, reply_notification, at_notification, like_notification, system_notification
			 FROM message_settings WHERE user_id = $1`, userID)
		var settings = map[string]interface{}{
			"private_message_notification": 1, "reply_notification": 1,
			"at_notification": 1, "like_notification": 1, "system_notification": 1,
		}
		var p, rp, at, lk, sys int32
		if err := row.Scan(&p, &rp, &at, &lk, &sys); err == nil {
			settings["private_message_notification"] = p
			settings["reply_notification"] = rp
			settings["at_notification"] = at
			settings["like_notification"] = lk
			settings["system_notification"] = sys
		}
		json.NewEncoder(w).Encode(settings)
	case "PUT":
		uid, ok := httputil.RequireUser(w, r)
		if !ok {
			return
		}
		var req map[string]interface{}
		if !httputil.BindJSON(w, r, &req) {
			return
		}
		_, _ = h.svc.repo.db.ExecContext(r.Context(),
			`INSERT INTO message_settings (user_id) VALUES ($1) ON CONFLICT DO NOTHING`, uid)
		// 列名必须来自白名单，禁止把请求 key 拼进 SQL（SQL 注入）。
		allowed := map[string]string{
			"private_message_notification": "private_message_notification",
			"reply_notification":           "reply_notification",
			"at_notification":              "at_notification",
			"like_notification":            "like_notification",
			"system_notification":          "system_notification",
		}
		for k, v := range req {
			col, ok := allowed[k]
			if !ok {
				continue // 未知字段忽略，不进 SQL
			}
			if _, err := h.svc.repo.db.ExecContext(r.Context(),
				fmt.Sprintf(`UPDATE message_settings SET %s = $1, updated_at = NOW() WHERE user_id = $2`, col), v, uid); err != nil {
				httputil.WriteError(w, http.StatusInternalServerError, "更新失败")
				return
			}
		}
		httputil.WriteOK(w, map[string]string{"status": "ok"})
	}
}

func (h *UserExtendHandler) handleCreatorSettings(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserIDFromHeader(r)
	switch r.Method {
	case "GET":
		row := h.svc.repo.db.QueryRowContext(r.Context(),
			`SELECT COALESCE(default_category_id,0), auto_publish, comment_notify, like_notify, follow_notify
			 FROM creator_settings WHERE user_id = $1`, userID)
		var s = map[string]interface{}{
			"default_category_id": 0, "auto_publish": 0, "comment_notify": 1, "like_notify": 1, "follow_notify": 1,
		}
		var catID, auto, cmt, lk, flw int32
		if err := row.Scan(&catID, &auto, &cmt, &lk, &flw); err == nil {
			s["default_category_id"] = catID
			s["auto_publish"] = auto
			s["comment_notify"] = cmt
			s["like_notify"] = lk
			s["follow_notify"] = flw
		}
		json.NewEncoder(w).Encode(s)
	case "PUT":
		uid, ok := httputil.RequireUser(w, r)
		if !ok {
			return
		}
		var req map[string]interface{}
		if !httputil.BindJSON(w, r, &req) {
			return
		}
		_, _ = h.svc.repo.db.ExecContext(r.Context(),
			`INSERT INTO creator_settings (user_id) VALUES ($1) ON CONFLICT DO NOTHING`, uid)
		allowed := map[string]string{
			"default_category_id": "default_category_id",
			"auto_publish":        "auto_publish",
			"comment_notify":      "comment_notify",
			"like_notify":         "like_notify",
			"follow_notify":       "follow_notify",
		}
		for k, v := range req {
			col, ok := allowed[k]
			if !ok {
				continue
			}
			if _, err := h.svc.repo.db.ExecContext(r.Context(),
				fmt.Sprintf(`UPDATE creator_settings SET %s = $1, updated_at = NOW() WHERE user_id = $2`, col), v, uid); err != nil {
				httputil.WriteError(w, http.StatusInternalServerError, "更新失败")
				return
			}
		}
		httputil.WriteOK(w, map[string]string{"status": "ok"})
	}
}

// handleMe 返回当前登录用户信息（等价于 /user/info，但用 me 语义）。
//
// @Summary      当前登录用户信息
// @Description  通过 Authorization header 中的 JWT 解析 user id，返回该用户公开信息
// @Tags         user
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  string  "User public info"
// @Failure      401  {string}  string  "未登录"
// @Router       /user/me [get]
func (h *UserExtendHandler) handleMe(w http.ResponseWriter, r *http.Request) {
	uid, ok := httputil.RequireUser(w, r)
	if !ok {
		return
	}
	switch r.Method {
	case http.MethodGet:
		user, err := h.svc.repo.FindByID(r.Context(), uid)
		if err != nil {
			errors.WriteHTTPError(w, errors.ErrNotFound("user not found"))
			return
		}
		var followerCount, followingCount, likeCount, manuscriptCount, dynamicCount int64
		_ = h.svc.repo.db.QueryRowContext(r.Context(),
			`SELECT COUNT(*) FROM follows WHERE following_id = $1`, uid).Scan(&followerCount)
		_ = h.svc.repo.db.QueryRowContext(r.Context(),
			`SELECT COUNT(*) FROM follows WHERE follower_id = $1`, uid).Scan(&followingCount)
		_ = h.svc.repo.db.QueryRowContext(r.Context(),
			`SELECT COALESCE(SUM(like_count),0) FROM manuscripts WHERE user_id = $1`, uid).Scan(&likeCount)
		_ = h.svc.repo.db.QueryRowContext(r.Context(),
			`SELECT COUNT(*) FROM manuscripts WHERE user_id = $1`, uid).Scan(&manuscriptCount)
		_ = h.svc.repo.db.QueryRowContext(r.Context(),
			`SELECT COUNT(*) FROM user_dynamics WHERE user_id = $1`, uid).Scan(&dynamicCount)
		httputil.WriteOK(w, map[string]interface{}{
			"id":               user.ID,
			"username":         user.Username,
			"nickname":         user.Nickname,
			"avatar":           user.Avatar,
			"avatar_url":       user.Avatar,
			"introduction":     "",
			"sign":             "",
			"level":            user.Level,
			"experience":       user.Experience,
			"maxExperience":    LevelThreshold(user.Level),
			"follower_count":   followerCount,
			"following_count":  followingCount,
			"like_count":       likeCount,
			"manuscript_count": manuscriptCount,
			"dynamic_count":    dynamicCount,
			"coin_count":       user.CoinCount,
			"gender":           user.Gender,
			"created_at":       user.CreatedAt.UTC().Format(time.RFC3339),
		})
	case http.MethodPut:
		var body map[string]interface{}
		if !httputil.BindJSON(w, r, &body) {
			return
		}
		for k, v := range body {
			switch k {
			case "nickname":
				if s, ok := v.(string); ok && s != "" {
					var exists int
					_ = h.svc.repo.db.QueryRowContext(r.Context(),
						`SELECT COUNT(*) FROM users WHERE nickname = $1 AND id != $2`, s, uid).Scan(&exists)
					if exists > 0 {
						httputil.WriteError(w, http.StatusConflict, "昵称已存在")
						return
					}
					_, _ = h.svc.repo.db.ExecContext(r.Context(),
						`UPDATE users SET nickname = $1, updated_at = NOW() WHERE id = $2`, s, uid)
				}
			case "avatar", "avatar_url":
				if s, ok := v.(string); ok && s != "" {
					_, _ = h.svc.repo.db.ExecContext(r.Context(),
						`UPDATE users SET avatar = $1, updated_at = NOW() WHERE id = $2`, s, uid)
				}
			}
		}
		httputil.WriteOK(w, map[string]interface{}{"status": "ok"})
	default:
		httputil.WriteError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (h *UserExtendHandler) handleMeAvatar(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		httputil.WriteError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	uid, ok := httputil.RequireUser(w, r)
	if !ok {
		return
	}
	var body struct {
		Avatar string `json:"avatar"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Avatar == "" {
		httputil.WriteError(w, http.StatusBadRequest, "avatar required")
		return
	}
	_, err := h.svc.repo.db.ExecContext(r.Context(),
		`UPDATE users SET avatar = $1, updated_at = NOW() WHERE id = $2`, body.Avatar, uid)
	if err != nil {
		errors.WriteHTTPError(w, errors.ErrInternal("update avatar failed"))
		return
	}
	httputil.WriteOK(w, map[string]interface{}{"status": "ok"})
}

// handleUserByID 按用户 id 返回公开信息（空间页接口）。
//
// @Summary      按 id 取用户公开信息
// @Description  返回指定用户公开信息（头像/昵称/签名/粉丝数等），用于个人空间页
// @Tags         user
// @Produce      json
// @Param        id  path      int  true  "用户 id"
// @Success      200 {object}  string  "User public info"
// @Failure      404 {string}  string  "用户不存在"
// @Router       /user/{id} [get]
func (h *UserExtendHandler) handleUserByID(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/v1/user/")
	// Handle avatar upload: /api/v1/user/{id}/avatar
	if strings.HasSuffix(idStr, "/avatar") {
		h.handleAvatarUpload(w, r)
		return
	}
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		httputil.WriteError(w, http.StatusNotFound, "not found")
		return
	}

	// PUT: 更新用户资料（简介、公告等）
	if r.Method == "PUT" || r.Method == "PATCH" {
		// FINDING-029 修复：资料更新需认证且仅限本人（admin 可代改）；
		// 此前未认证者可覆写任意用户资料（昵称/公告/简介/性别/封面）。
		if httputil.GetAdminIDFromHeader(r) == 0 {
			uid, ok := httputil.RequireUser(w, r)
			if !ok {
				return
			}
			if uid != id {
				httputil.WriteError(w, http.StatusForbidden, "forbidden: can only update own profile")
				return
			}
		}
		var req map[string]interface{}
		if !httputil.BindJSON(w, r, &req) {
			return
		}
		allowed := []string{"signature", "announcement", "bio", "gender", "nickname", "cover"}
		sets := []string{}
		args := []interface{}{}
		argIdx := 1
		for _, field := range allowed {
			if val, ok := req[field]; ok {
				sets = append(sets, fmt.Sprintf("%s = $%d", field, argIdx))
				args = append(args, val)
				argIdx++
			}
		}
		if len(sets) == 0 {
			httputil.WriteError(w, http.StatusBadRequest, "no updatable fields")
			return
		}
		args = append(args, id)
		query := fmt.Sprintf("UPDATE users SET %s, updated_at = NOW() WHERE id = $%d", strings.Join(sets, ", "), argIdx) //nolint:gosec // G201: sets 由代码内字段名构造,非用户输入
		if _, err := h.svc.repo.db.ExecContext(r.Context(), query, args...); err != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "更新失败")
			return
		}
		httputil.WriteOK(w, map[string]interface{}{"status": "ok"})
		return
	}

	user, err := h.svc.repo.FindByID(r.Context(), id)
	if err != nil {
		if stderrors.Is(err, sql.ErrNoRows) {
			httputil.WriteError(w, http.StatusNotFound, "user not found")
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "database error")
		return
	}
	var followerCount, followingCount, totalLikeCount, totalViewCount, dynamicCount int64
	_ = h.svc.repo.db.QueryRowContext(r.Context(),
		`SELECT COUNT(*) FROM follows WHERE following_id = $1`, id).Scan(&followerCount)
	_ = h.svc.repo.db.QueryRowContext(r.Context(),
		`SELECT COUNT(*) FROM follows WHERE follower_id = $1`, id).Scan(&followingCount)
	_ = h.svc.repo.db.QueryRowContext(r.Context(),
		`SELECT COALESCE(SUM(like_count),0) FROM manuscripts WHERE user_id = $1`, id).Scan(&totalLikeCount)
	_ = h.svc.repo.db.QueryRowContext(r.Context(),
		`SELECT COALESCE(SUM(view_count),0) FROM manuscripts WHERE user_id = $1`, id).Scan(&totalViewCount)
	_ = h.svc.repo.db.QueryRowContext(r.Context(),
		`SELECT COUNT(*) FROM user_dynamics WHERE user_id = $1 AND status = 0`, id).Scan(&dynamicCount)
	var signature, announcement, bio string
	var gender int64
	var birthdate *time.Time
	_ = h.svc.repo.db.QueryRowContext(r.Context(),
		`SELECT COALESCE(signature,''), COALESCE(announcement,''), COALESCE(bio,''), COALESCE(gender,0), birthdate FROM users WHERE id = $1`,
		id).Scan(&signature, &announcement, &bio, &gender, &birthdate)
	var tags []string
	rows, err := h.svc.repo.db.QueryContext(r.Context(),
		`SELECT tag_name FROM user_tags WHERE user_id = $1`, id)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var t string
			if err := rows.Scan(&t); err == nil {
				tags = append(tags, t)
			}
		}
	}
	httputil.WriteOK(w, map[string]interface{}{
		"id":             user.ID,
		"username":       user.Username,
		"nickname":       user.Nickname,
		"avatar":         user.Avatar,
		"avatar_url":     user.Avatar,
		"level":          user.Level,
		"experience":     user.Experience,
		"maxExperience":  LevelThreshold(user.Level),
		"signature":      signature,
		"announcement":   announcement,
		"bio":            bio,
		"gender":         gender,
		"birthdate":      birthdate,
		"tags":           tags,
		"followerCount":  followerCount,
		"followingCount": followingCount,
		"dynamicCount":   dynamicCount,
		"totalLikeCount": totalLikeCount,
		"totalViewCount": totalViewCount,
		"created_at":     user.CreatedAt.UTC().Format(time.RFC3339),
	})
}

func (h *UserExtendHandler) handleAvatarUpload(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "method not allowed", 405)
		return
	}
	idStr := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/api/v1/user/"), "/avatar")
	uid, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || uid <= 0 {
		http.Error(w, "invalid user id", 400)
		return
	}
	if err := r.ParseMultipartForm(32 << 20); err != nil { //nolint:gosec // G120: 已显式限制上限
		http.Error(w, "parse form: "+err.Error(), 400)
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "file required", 400)
		return
	}
	defer file.Close() //nolint:errcheck // defer 关闭/回滚
	dir := "/tmp/mybilibili-uploads/avatars"
	_ = os.MkdirAll(dir, 0o750)
	ext := filepath.Ext(header.Filename)
	if ext == "" {
		ext = ".jpg"
	}
	name := fmt.Sprintf("u%d_%d%s", uid, time.Now().Unix(), ext)
	dst := filepath.Join(dir, name)
	f, err := os.Create(dst)
	if err != nil {
		http.Error(w, "create file: "+err.Error(), 500)
		return
	}
	io.Copy(f, file)
	f.Close()
	_, _ = imageutil.CompressAndReplace(dst)
	avatarURL := "/uploads/avatars/" + filepath.Base(dst)
	_, dbErr := h.svc.repo.db.ExecContext(r.Context(),
		`UPDATE users SET avatar = $1, updated_at = NOW() WHERE id = $2`, avatarURL, uid)
	if dbErr != nil {
		http.Error(w, "update avatar: "+dbErr.Error(), 500)
		return
	}
	httputil.WriteOK(w, map[string]interface{}{"url": avatarURL})
}

func (h *UserExtendHandler) handleCaptcha(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/v1/captcha/")
	switch path {
	case "new":
		// 算术验证码无密码学需求（答案随 challenge 存库校验），math/rand 足够
		a := mrand.Intn(50) + 1 //nolint:gosec // G404: 算术 captcha 无需 crypto/rand
		b := mrand.Intn(50) + 1 //nolint:gosec // G404: 同上
		answer := a + b
		captchaID := fmt.Sprintf("%d", time.Now().UnixNano())
		_, _ = h.svc.repo.db.ExecContext(r.Context(),
			`INSERT INTO verification_codes (identifier, code_type, code_value, expires_at)
			 VALUES ($1, 'captcha', $2, NOW() + INTERVAL '5 minutes')`,
			captchaID, fmt.Sprintf("%d", answer))
		httputil.WriteOK(w, map[string]string{
			"captchaId": captchaID,
			"question":  fmt.Sprintf("%d+%d=?", a, b),
		})
	case "verify":
		var req struct {
			CaptchaID string `json:"captchaId"`
			Answer    string `json:"answer"`
		}
		json.NewDecoder(r.Body).Decode(&req)
		if req.CaptchaID == "" || req.Answer == "" {
			httputil.WriteOK(w, false)
			return
		}
		var id int64
		err := h.svc.repo.db.QueryRowContext(r.Context(),
			`SELECT id FROM verification_codes
			 WHERE identifier = $1 AND code_type = 'captcha' AND code_value = $2 AND used = 0
			  AND expires_at > NOW() ORDER BY expires_at DESC LIMIT 1`,
			req.CaptchaID, req.Answer).Scan(&id)
		if err != nil {
			httputil.WriteOK(w, false)
			return
		}
		_ = h.svc.repo.MarkEmailCodeUsed(r.Context(), id)
		httputil.WriteOK(w, true)
	}
}

//nolint:gosec // G707: to 已过滤 CR/LF,from 来自环境变量
func sendEmail(to, code string) {
	host := os.Getenv("SMTP_HOST")
	port := os.Getenv("SMTP_PORT")
	user := os.Getenv("SMTP_USER")
	pass := os.Getenv("SMTP_PASS")
	from := os.Getenv("SMTP_FROM")
	if host == "" || port == "" || from == "" {
		log.Printf("SMTP not configured, skipping email to %s", to)
		return
	}
	auth := smtp.PlainAuth("", user, pass, host)
	// 收件人拼进 SMTP 头前必须消毒：过滤 CR/LF 防头注入（G707）。
	to = strings.NewReplacer("\r", "", "\n", "").Replace(to)
	if strings.ContainsAny(to, "\r\n") || to == "" {
		log.Printf("invalid recipient, skip email")
		return
	}
	msg := []byte(fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\n\r\n%s",
		from, to, "Your verification code", fmt.Sprintf("Your verification code is: %s\n\nThis code expires in 10 minutes.", code)))
	addr := host + ":" + port
	if err := smtp.SendMail(addr, auth, from, []string{to}, msg); err != nil {
		log.Printf("send email to %s: %v", to, err)
	}
}

var _ = time.Now

// secureRandomInt 返回 [0,n) 的密码学安全随机数。
// 用于邮箱验证码等不可预测场景；失败时回落 0（调用方仍会写库过期）。
func secureRandomInt(n int) int {
	if n <= 0 {
		return 0
	}
	v, err := rand.Int(rand.Reader, big.NewInt(int64(n)))
	if err != nil {
		return 0
	}
	return int(v.Int64())
}

// captchaRequired 生产默认强制校验图形验证码；仅 dev/test 显式设 CAPTCHA_DISABLED=true 才关闭。
// 绝不因"没配置"就关闭——否则又回到"配置页上有、后端不执行"的摆设状态。
func captchaRequired() bool {
	v := strings.TrimSpace(os.Getenv("CAPTCHA_DISABLED"))
	return v == "" || (strings.ToLower(v) != "true" && v != "1")
}

// consumeCaptcha 校验并消费一次性算术验证码。
// 返回 false 表示缺失/错误/过期/已使用，调用方应拒绝请求。
func (h *UserExtendHandler) consumeCaptcha(ctx context.Context, captchaID, answer string) bool {
	if captchaID == "" || answer == "" {
		return false
	}
	var id int64
	err := h.svc.repo.db.QueryRowContext(ctx,
		`SELECT id FROM verification_codes
		 WHERE identifier = $1 AND code_type = 'captcha' AND code_value = $2 AND used = 0
		  AND expires_at > NOW() ORDER BY expires_at DESC LIMIT 1`,
		captchaID, answer).Scan(&id)
	if err != nil {
		return false
	}
	_ = h.svc.repo.MarkEmailCodeUsed(ctx, id)
	return true
}
