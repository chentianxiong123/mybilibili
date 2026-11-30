package user

import (
	"crypto/sha256"
	"fmt"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

// 密码哈希统一入口。存量用户用无盐 SHA-256（历史遗留），新密码一律 bcrypt。
// VerifyPassword 在校验旧格式成功后返回 needUpgrade=true，调用方应异步升级。

// HashPassword 生成 bcrypt 哈希（cost 默认 10）。
func HashPassword(plain string) (string, error) {
	if plain == "" {
		return "", fmt.Errorf("empty password")
	}
	b, err := bcrypt.GenerateFromPassword([]byte(plain), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// VerifyPassword 校验密码。返回 (是否通过, 是否需要升级到 bcrypt, 错误)。
// 兼容三种历史格式：
//   - $2a$/$2b$/$2y$ 前缀 → bcrypt
//   - 64 位十六进制 → 旧无盐 sha256（需升级）
func VerifyPassword(stored, plain string) (ok bool, needUpgrade bool) {
	if strings.HasPrefix(stored, "$2") {
		return bcrypt.CompareHashAndPassword([]byte(stored), []byte(plain)) == nil, false
	}
	// 旧格式：sha256 hex
	if len(stored) == 64 {
		return sha256hex(plain) == stored, true
	}
	return false, false
}

func sha256hex(s string) string {
	h := sha256.Sum256([]byte(s))
	return fmt.Sprintf("%x", h)
}
