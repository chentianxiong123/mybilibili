// Package twofa 实现基于 TOTP（RFC 6238）的双因素认证。
//
// 设计要点：
//   - 用 pquerna/otp 标准库生成/校验 6 位 TOTP，兼容 Google Authenticator / 1Password。
//   - secret 用 AES-GCM 加密后落库；密钥来自 TWOFA_ENCRYPTION_KEY（32 字节 hex）。
//     未配置密钥时**禁用** 2FA 功能（fail-closed），避免明文落库。
//   - 恢复码一次性使用，bcrypt 哈希存储。
package twofa

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"
	"golang.org/x/crypto/bcrypt"
)

const issuer = "mybilibili"

var (
	ErrDisabled   = errors.New("2fa is disabled: TWOFA_ENCRYPTION_KEY not configured")
	ErrInvalid    = errors.New("invalid 2fa code")
	ErrNotEnabled = errors.New("2fa is not enabled")
)

// Config 由环境变量构造。
type Config struct {
	enabled bool
	gcm     cipher.AEAD
}

func NewConfigFromEnv() (*Config, error) {
	raw := strings.TrimSpace(os.Getenv("TWOFA_ENCRYPTION_KEY"))
	if raw == "" {
		return &Config{}, nil // 功能关闭
	}
	key, err := hex.DecodeString(raw)
	if err != nil || len(key) != 32 {
		return nil, fmt.Errorf("TWOFA_ENCRYPTION_KEY 必须是 32 字节 hex 编码")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	return &Config{enabled: true, gcm: gcm}, nil
}

func (c *Config) Enabled() bool { return c != nil && c.enabled }

func (c *Config) encrypt(plain string) (string, error) {
	if !c.Enabled() {
		return "", ErrDisabled
	}
	nonce := make([]byte, c.gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}
	return hex.EncodeToString(c.gcm.Seal(nonce, nonce, []byte(plain), nil)), nil
}

func (c *Config) decrypt(encoded string) (string, error) {
	if !c.Enabled() {
		return "", ErrDisabled
	}
	raw, err := hex.DecodeString(encoded)
	if err != nil {
		return "", err
	}
	n := c.gcm.NonceSize()
	if len(raw) < n {
		return "", errors.New("invalid encrypted secret")
	}
	plain, err := c.gcm.Open(nil, raw[:n], raw[n:], nil)
	if err != nil {
		return "", err
	}
	return string(plain), nil
}

// Setup 生成一个新的 TOTP secret（尚未启用），返回 otpauth URI 供前端展示二维码。
func (c *Config) Setup(account string) (secret, otpauth string, err error) {
	if !c.Enabled() {
		return "", "", ErrDisabled
	}
	key, err := totp.Generate(totp.GenerateOpts{
		Issuer:      issuer,
		AccountName: account,
		Period:      30,
		Digits:      otp.DigitsSix,
		Algorithm:   otp.AlgorithmSHA1,
	})
	if err != nil {
		return "", "", err
	}
	return key.Secret(), key.URL(), nil
}

// EncryptSecret 加密 secret 供入库。
func (c *Config) EncryptSecret(secret string) (string, error) { return c.encrypt(secret) }

// DecryptSecretForVerify 解密入库的 secret 供校验使用。
func (c *Config) DecryptSecretForVerify(encoded string) (string, error) { return c.decrypt(encoded) }

// Verify 校验 6 位 TOTP；code 为恢复码时由 VerifyRecovery 处理。
func Verify(secret, code string) bool {
	if secret == "" || len(code) != 6 {
		return false
	}
	return totp.Validate(code, secret)
}

// IssueRecoveryCodes 生成 8 个一次性恢复码（10 位大写字母数字，去掉易混淆字符）。
func IssueRecoveryCodes() ([]string, []string, error) {
	const alphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	const count, length = 8, 10
	plain := make([]string, 0, count)
	hashes := make([]string, 0, count)
	for i := 0; i < count; i++ {
		buf := make([]byte, length)
		if _, err := rand.Read(buf); err != nil {
			return nil, nil, err
		}
		for j := range buf {
			buf[j] = alphabet[int(buf[j])%len(alphabet)]
		}
		code := string(buf)
		h, err := bcrypt.GenerateFromPassword([]byte(code), bcrypt.DefaultCost)
		if err != nil {
			return nil, nil, err
		}
		plain = append(plain, code)
		hashes = append(hashes, string(h))
	}
	return plain, hashes, nil
}

// ConsumeRecovery 校验并消耗一个恢复码，返回剩余哈希列表。
// 恢复码只匹配一次，防止重放。
func ConsumeRecovery(hashesJSON, code string) (bool, string, error) {
	var hashes []string
	if err := json.Unmarshal([]byte(hashesJSON), &hashes); err != nil {
		return false, hashesJSON, err
	}
	found := -1
	for i, h := range hashes {
		if bcrypt.CompareHashAndPassword([]byte(h), []byte(code)) == nil {
			found = i
			break
		}
	}
	if found < 0 {
		return false, hashesJSON, nil
	}
	hashes = append(hashes[:found], hashes[found+1:]...)
	out, err := json.Marshal(hashes)
	if err != nil {
		return false, hashesJSON, err
	}
	return true, string(out), nil
}

// Store 2FA 记录存储。
type Store interface {
	Get(ctx context.Context, userID int64) (secret string, enabled bool, recovery string, found bool, err error)
	UpsertPending(ctx context.Context, userID int64, encryptedSecret string) error
	Enable(ctx context.Context, userID int64, recoveryJSON string) error
	Disable(ctx context.Context, userID int64) error
	UpdateRecovery(ctx context.Context, userID int64, recoveryJSON string) error
}

// VerifyLogin 登录时校验：用户启用 2FA 时 code 必填，TOTP 或恢复码任一通过即可。
// 恢复码被消耗后写回 store。
func VerifyLogin(ctx context.Context, cfg *Config, store Store, userID int64, code string) error {
	if code == "" {
		return ErrInvalid
	}
	secret, enabled, recovery, found, err := store.Get(ctx, userID)
	if err != nil {
		return err
	}
	if !found || !enabled {
		return ErrNotEnabled // 未启用不需要 2FA，调用方据此放行
	}
	plain, err := cfg.decrypt(secret)
	if err != nil {
		return err
	}
	if Verify(plain, code) {
		return nil
	}
	ok, remaining, err := ConsumeRecovery(recovery, code)
	if err != nil {
		return err
	}
	if !ok {
		return ErrInvalid
	}
	return store.UpdateRecovery(ctx, userID, remaining)
}

// NewTimestep 供测试生成当前时间窗的 TOTP code。
func NewTimestep(secret string, at time.Time) (string, error) {
	return totp.GenerateCode(secret, at)
}
