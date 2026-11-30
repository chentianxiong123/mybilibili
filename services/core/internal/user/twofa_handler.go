package user

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"mybilibili/core/internal/twofa"
	"mybilibili/pkg/httputil"
)

func (h *UserExtendHandler) twofaReady() bool {
	return h.twofa != nil && h.twofa.cfg != nil && h.twofa.cfg.Enabled() && h.twofa.store != nil
}

func (h *UserExtendHandler) userIDFromRequest(r *http.Request) int64 {
	id, _ := strconv.ParseInt(r.Header.Get("X-User-Id"), 10, 64)
	return id
}

// handle2FASetup 生成新的 TOTP secret（未启用），返回 otpauth URI 供前端生成二维码。
func (h *UserExtendHandler) handle2FASetup(w http.ResponseWriter, r *http.Request) {
	if !h.twofaReady() || h.userIDFromRequest(r) <= 0 {
		httputil.WriteError(w, http.StatusForbidden, "2fa unavailable or unauthenticated")
		return
	}
	uid := h.userIDFromRequest(r)
	secret, otpauth, err := h.twofa.cfg.Setup(strconv.FormatInt(uid, 10))
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "setup failed")
		return
	}
	enc, err := h.twofa.cfg.EncryptSecret(secret)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "encrypt failed")
		return
	}
	if err := h.twofa.store.UpsertPending(r.Context(), uid, enc); err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "save failed")
		return
	}
	httputil.WriteOK(w, map[string]any{"otpauth": otpauth, "secret": secret})
}

// handle2FAConfirm 校验用户输入的 6 位 code，通过则启用并下发一次性恢复码。
func (h *UserExtendHandler) handle2FAConfirm(w http.ResponseWriter, r *http.Request) {
	if !h.twofaReady() || h.userIDFromRequest(r) <= 0 {
		httputil.WriteError(w, http.StatusForbidden, "2fa unavailable or unauthenticated")
		return
	}
	var req struct {
		Code string `json:"code"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || len(req.Code) != 6 {
		httputil.WriteError(w, http.StatusBadRequest, "invalid code")
		return
	}
	uid := h.userIDFromRequest(r)
	enc, enabled, _, _, err := h.twofa.store.Get(r.Context(), uid)
	if err != nil || enc == "" || enabled {
		httputil.WriteError(w, http.StatusBadRequest, "no pending setup")
		return
	}
	secret, err := h.twofa.cfg.DecryptSecretForVerify(enc)
	if err != nil || !twofa.Verify(secret, req.Code) {
		httputil.WriteError(w, http.StatusBadRequest, "invalid code")
		return
	}
	plain, hashes, err := twofa.IssueRecoveryCodes()
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "recovery generation failed")
		return
	}
	data, _ := json.Marshal(hashes)
	if err := h.twofa.store.Enable(r.Context(), uid, string(data)); err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "enable failed")
		return
	}
	httputil.WriteOK(w, map[string]any{"enabled": true, "recoveryCodes": plain})
}

// handle2FADisable 关闭 2FA：需当前 TOTP code（未启用时直接返回 ok）。
func (h *UserExtendHandler) handle2FADisable(w http.ResponseWriter, r *http.Request) {
	if !h.twofaReady() || h.userIDFromRequest(r) <= 0 {
		httputil.WriteError(w, http.StatusForbidden, "2fa unavailable or unauthenticated")
		return
	}
	var req struct {
		Code string `json:"code"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	uid := h.userIDFromRequest(r)
	_, enabled, _, _, err := h.twofa.store.Get(r.Context(), uid)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "store error")
		return
	}
	if !enabled {
		httputil.WriteOK(w, map[string]any{"enabled": false})
		return
	}
	enc, _, _, _, _ := h.twofa.store.Get(r.Context(), uid)
	secret, err := h.twofa.cfg.DecryptSecretForVerify(enc)
	if err != nil || !twofa.Verify(secret, req.Code) {
		httputil.WriteError(w, http.StatusBadRequest, "invalid code")
		return
	}
	if err := h.twofa.store.Disable(r.Context(), uid); err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "disable failed")
		return
	}
	httputil.WriteOK(w, map[string]any{"enabled": false})
}

// handle2FAStatus 查询当前用户 2FA 是否已启用（不泄露 secret）。
func (h *UserExtendHandler) handle2FAStatus(w http.ResponseWriter, r *http.Request) {
	uid := h.userIDFromRequest(r)
	if uid <= 0 {
		httputil.WriteOK(w, map[string]any{"enabled": false, "available": h.twofaReady()})
		return
	}
	enabled := false
	if h.twofaReady() {
		_, e, _, _, err := h.twofa.store.Get(r.Context(), uid)
		enabled = err == nil && e
	}
	httputil.WriteOK(w, map[string]any{"enabled": enabled, "available": h.twofaReady()})
}

// verify2FAOnLogin 登录成功后调用：启用 2FA 时校验 code，未启用直接放行。
// 返回 false 时 handler 不得下发会话 cookie。
func (h *UserExtendHandler) verify2FAOnLogin(r *http.Request, userID int64, code string) bool {
	if !h.twofaReady() {
		return true // 功能未配置，兼容存量
	}
	_, enabled, _, _, err := h.twofa.store.Get(r.Context(), userID)
	if err != nil {
		return false // fail-closed
	}
	if !enabled {
		return true
	}
	err = twofa.VerifyLogin(r.Context(), h.twofa.cfg, h.twofa.store, userID, strings.TrimSpace(code))
	return err == nil
}
