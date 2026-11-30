package twofa

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func testConfig(t *testing.T) *Config {
	t.Helper()
	t.Setenv("TWOFA_ENCRYPTION_KEY", strings.Repeat("ab", 32))
	cfg, err := NewConfigFromEnv()
	if err != nil {
		t.Fatal(err)
	}
	return cfg
}

func TestConfig_DisabledWithoutKey(t *testing.T) {
	t.Setenv("TWOFA_ENCRYPTION_KEY", "")
	cfg, err := NewConfigFromEnv()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Enabled() {
		t.Fatal("未配置密钥时必须关闭 2FA")
	}
	if _, _, err := cfg.Setup("u"); err != ErrDisabled {
		t.Fatalf("期望 ErrDisabled, got %v", err)
	}
}

func TestConfig_EncryptDecryptRoundTrip(t *testing.T) {
	cfg := testConfig(t)
	enc, err := cfg.EncryptSecret("JBSWY3DPEHPK3PXP")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(enc, "JBSWY") {
		t.Fatal("secret 不得明文入库")
	}
	plain, err := cfg.DecryptSecretForVerify(enc)
	if err != nil || plain != "JBSWY3DPEHPK3PXP" {
		t.Fatalf("roundtrip 失败: %q %v", plain, err)
	}
}

func TestTOTP_VerifyAndReplay(t *testing.T) {
	cfg := testConfig(t)
	secret, otpauth, err := cfg.Setup("123")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(otpauth, "otpauth://totp/") {
		t.Fatalf("otpauth URI 不正确: %s", otpauth)
	}
	code, err := NewTimestep(secret, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if !Verify(secret, code) {
		t.Fatal("当前时间窗的 TOTP 应通过")
	}
	if !Verify(secret, code) {
		t.Fatal("TOTP 应可重复验证（时间窗内）")
	}
}

type memStore struct {
	secret   string
	enabled  bool
	recovery string
	found    bool
}

func (m *memStore) Get(context.Context, int64) (string, bool, string, bool, error) {
	return m.secret, m.enabled, m.recovery, m.found, nil
}
func (m *memStore) UpsertPending(_ context.Context, _ int64, s string) error {
	m.secret, m.found = s, true
	return nil
}
func (m *memStore) Enable(_ context.Context, _ int64, r string) error {
	m.enabled, m.recovery = true, r
	return nil
}
func (m *memStore) Disable(context.Context, int64) error { m.enabled = false; return nil }
func (m *memStore) UpdateRecovery(_ context.Context, _ int64, r string) error {
	m.recovery = r
	return nil
}

func TestVerifyLogin_TOTPAndRecovery(t *testing.T) {
	cfg := testConfig(t)
	secret, _, _ := cfg.Setup("1")
	enc, _ := cfg.EncryptSecret(secret)
	plain, hashes, _ := IssueRecoveryCodes()
	hj, _ := json.Marshal(hashes)
	st := &memStore{secret: enc, enabled: true, recovery: string(hj), found: true}
	ctx := context.Background()

	code, _ := NewTimestep(secret, time.Now())
	if err := VerifyLogin(ctx, cfg, st, 1, code); err != nil {
		t.Fatalf("TOTP 登录应通过: %v", err)
	}
	// 恢复码：第一次通过，第二次拒绝（防重放）
	if err := VerifyLogin(ctx, cfg, st, 1, plain[0]); err != nil {
		t.Fatalf("恢复码首次应通过: %v", err)
	}
	if err := VerifyLogin(ctx, cfg, st, 1, plain[0]); err != ErrInvalid {
		t.Fatalf("恢复码重用应拒绝, got %v", err)
	}
	if err := VerifyLogin(ctx, cfg, st, 1, "000000"); err != ErrInvalid {
		t.Fatalf("错误码应拒绝, got %v", err)
	}
	// 未启用时返回 ErrNotEnabled，调用方据此放行
	st.enabled = false
	if err := VerifyLogin(ctx, cfg, st, 1, code); err != ErrNotEnabled {
		t.Fatalf("未启用应返回 ErrNotEnabled, got %v", err)
	}
}
