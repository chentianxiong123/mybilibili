// Package auth 提供统一 JWT 签发/验证能力。
// 设计目标：整个系统（普通用户 + 管理员）使用同一套 HS256 secret，
// 通过 claims 中的 Role/IsAdmin 区分身份。Traefik 网关全权验签后注入身份头，
// 各服务只信任头（HTTP）或通过 gRPC 拦截器验签（服务间调用）。
package auth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"mybilibili/pkg/config"
	"strconv"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// Role 常量
const (
	RoleUser  = "user"
	RoleAdmin = "admin"
)

// Token 用途标记。访问令牌与刷新令牌共用同一个 secret，若不区分，
// 把 7 天的刷新令牌塞进访问位就能绕过 24 小时的访问令牌有效期。
// 旧令牌没有该字段，按访问令牌处理以保持兼容。
const (
	TokenTypeAccess = "access"
	// TokenTypeRefresh 普通用户刷新令牌。
	TokenTypeRefresh = "refresh"
	// TokenTypeAdminRefresh 管理员刷新令牌。
	//
	// 必须与用户刷新令牌分型：两张令牌的载荷结构完全相同，而 admin_users.id 与
	// users.id 是两套各自独立的自增 ID。若共用 typ=refresh，拿普通用户的刷新令牌
	// 打后台刷新口、按同一 user_id 查 admin_users 表，就能换到同 id 的管理员身份——
	// id 稍小一点就必然撞上，是实打实的越权。
	TokenTypeAdminRefresh = "admin_refresh"
)

// NewJTI 生成 128bit 十六进制令牌标识（无外部依赖）。
func NewJTI() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		// rand.Read 自 Go1.20 起永不返回错误；退化用时间兜底，避免 panic
		ts := time.Now().UnixNano()
		for i := range b {
			b[i] = byte(ts >> (uint(i%8) * 8)) //nolint:gosec // G115: 故意取哈希字节,溢出是设计意图
		}
	}
	return hex.EncodeToString(b[:])
}

// Claims 标准身份声明。UserId 对应用户表或管理员表的 ID，靠 Role 区分。
type Claims struct {
	UserId  int64  `json:"user_id"`
	Role    string `json:"role,omitempty"`
	IsAdmin bool   `json:"is_admin,omitempty"`
	Typ     string `json:"typ,omitempty"`
	// Jti 单张令牌的唯一标识，是吊销名单的键。
	// 登出/改密时把它写进 Redis，该令牌立刻失效，不必等到自然过期。
	// 存量令牌没有 Jti（无法按张吊销），仍按有效处理。
	Jti string `json:"jti,omitempty"`
	jwt.RegisteredClaims
}

// IsAccess 是否为访问令牌（旧令牌无 typ，视作访问令牌）。
func (c *Claims) IsAccess() bool {
	return c == nil || c.Typ == "" || c.Typ == TokenTypeAccess
}

// IsUserRefresh 是否为普通用户刷新令牌。
// 旧令牌没有 typ 字段，按用户刷新处理以保持兼容（上线时存量都是用户令牌）。
func (c *Claims) IsUserRefresh() bool {
	return c == nil || c.Typ == "" || c.Typ == TokenTypeRefresh
}

// IsAdminRefresh 是否为管理员刷新令牌。
func (c *Claims) IsAdminRefresh() bool {
	return c != nil && c.Typ == TokenTypeAdminRefresh
}

// AccessRole 还原签发时使用的 role。
func (c *Claims) AccessRole() string {
	if c == nil {
		return RoleUser
	}
	if c.IsAdmin {
		return RoleAdmin
	}
	if c.Role != "" {
		return c.Role
	}
	return RoleUser
}

// JWT 封装的签发/验证工具。
type JWT struct {
	secret   string
	duration time.Duration
}

func NewJWT(secret string) *JWT {
	return &JWT{secret: secret, duration: 24 * time.Hour}
}

// DefaultSecret 与各服务 main.go 的本地回退值保持一致（仅 dev 兜底）。
const DefaultSecret = "dev-secret-change-in-production"

// JWTFromEnv 从 JWT_SECRET 环境变量构造 JWT，缺省回落到 DefaultSecret。
// 供无法走各服务 main.go 注入的场景（如服务间调用方）使用。
func JWTFromEnv() *JWT {
	return NewJWT(RequireJWTSecret())
}

// NewJWTWithDuration 允许自定义有效期（测试/短期 token 用）。
func NewJWTWithDuration(secret string, d time.Duration) *JWT {
	return &JWT{secret: secret, duration: d}
}

// Generate 签发普通用户 token。
func (j *JWT) Generate(userID int64) (string, error) {
	return j.GenerateWithRole(userID, RoleUser)
}

// GenerateAdmin 签发管理员 token（Role=admin, IsAdmin=true）。
func (j *JWT) GenerateAdmin(userID int64) (string, error) {
	return j.GenerateWithRole(userID, RoleAdmin)
}

// GenerateWithRole 按 role 签发 token。
func (j *JWT) GenerateWithRole(userID int64, role string) (string, error) {
	claims := Claims{
		UserId:  userID,
		Role:    role,
		IsAdmin: role == RoleAdmin,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(j.duration)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	claims.Jti = NewJTI()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(j.secret))
}

// GenerateRefresh 签发 7 天刷新 token（沿用旧行为）。
// Jti 由调用方通过 GenerateRefreshWithJTI 取走，用于"一次性消费"轮换。
func (j *JWT) GenerateRefresh(userID int64) (string, error) {
	tok, _, err := j.GenerateRefreshWithJTI(userID)
	return tok, err
}

// GenerateRefreshWithJTI 签发刷新令牌并返回其 Jti，供轮换记录使用。
func (j *JWT) GenerateRefreshWithJTI(userID int64) (string, string, error) {
	jti := NewJTI()
	claims := Claims{
		UserId: userID,
		Typ:    TokenTypeRefresh,
		Jti:    jti,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(7 * 24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tok, err := token.SignedString([]byte(j.secret))
	return tok, jti, err
}

// GenerateAdminRefresh 签发管理员刷新令牌（7 天）。
//
// 刻意**不**带 Role/IsAdmin：requirePermission 会直接读 claims.IsAdmin 却不检查 typ，
// 刷新令牌一旦标成管理员，它就成了 7 天有效的后台通行证，把 24 小时访问令牌的
// 有效期约束整个绕开。身份只在刷新完成的那一刻由 GenerateAdmin 重新签发。
func (j *JWT) GenerateAdminRefresh(userID int64) (string, error) {
	tok, _, err := j.GenerateAdminRefreshWithJTI(userID)
	return tok, err
}

// GenerateAdminRefreshWithJTI 签发管理员刷新令牌并返回其 Jti。
func (j *JWT) GenerateAdminRefreshWithJTI(userID int64) (string, string, error) {
	jti := NewJTI()
	claims := Claims{
		UserId: userID,
		Typ:    TokenTypeAdminRefresh,
		Jti:    jti,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(7 * 24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tok, err := token.SignedString([]byte(j.secret))
	return tok, jti, err
}

// Parse 验签并返回 claims。
func (j *JWT) Parse(tokenStr string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrSignatureInvalid
		}
		return []byte(j.secret), nil
	})
	if err != nil {
		return nil, err
	}
	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, jwt.ErrTokenInvalidClaims
	}
	return claims, nil
}

// ParseUserID 验签并返回 user_id（普通身份）。
func (j *JWT) ParseUserID(tokenStr string) (int64, error) {
	claims, err := j.Parse(tokenStr)
	if err != nil {
		return 0, err
	}
	return claims.UserId, nil
}

// ---- HTTP 辅助 ----

// BearerToken 从 Authorization 头提取 Bearer token。
func BearerToken(authHeader string) (string, bool) {
	if authHeader != "" && strings.HasPrefix(authHeader, "Bearer ") {
		return strings.TrimPrefix(authHeader, "Bearer "), true
	}
	return "", false
}

// ---- gRPC 拦截器 ----

// GRPCAuthInterceptor 从 gRPC metadata 的 authorization 取 JWT 验签，
// 将身份注入 context（key claimsKey）。服务间调用不走 Traefik，必须自验。
func (j *JWT) GRPCAuthInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		md, ok := metadata.FromIncomingContext(ctx)
		if !ok {
			return nil, status.Error(codes.Unauthenticated, "missing metadata")
		}
		auths := md.Get("authorization")
		if len(auths) == 0 {
			return nil, status.Error(codes.Unauthenticated, "missing token")
		}
		tokenStr, ok := BearerToken(auths[0])
		if !ok {
			tokenStr = auths[0]
		}
		claims, err := j.Parse(tokenStr)
		if err != nil || !claims.IsAccess() {
			return nil, status.Error(codes.Unauthenticated, "invalid token")
		}
		return handler(context.WithValue(ctx, claimsKey{}, claims), req)
	}
}

type claimsKey struct{}

// ClaimsFromContext 从 context 取已验签的 claims。
func ClaimsFromContext(ctx context.Context) (*Claims, bool) {
	c, ok := ctx.Value(claimsKey{}).(*Claims)
	return c, ok
}

// ---- 头注入（Traefik 全权验签后，后端读头） ----

// IdentityHeaders 从请求头读取由 Traefik 注入的身份。traefik 上游只注入
// X-User-Id / X-User-Role / X-Admin-Id，后端服务全信这些头（零信任第 1 层）。
func UserIDFromHeader(ctx context.Context, headers func(key string) string) int64 {
	s := headers("X-User-Id")
	if id, err := strconv.ParseInt(s, 10, 64); err == nil {
		return id
	}
	return 0
}

// AdminIDFromHeader 读 Traefik 注入的管理员 ID。
func AdminIDFromHeader(getHeader func(key string) string) int64 {
	s := getHeader("X-Admin-Id")
	if id, err := strconv.ParseInt(s, 10, 64); err == nil {
		return id
	}
	return 0
}

// RequireJWTSecret 返回生产可用的 JWT 密钥。
// 生产环境（APP_ENV=prod/production）未显式配置 JWT_SECRET 时直接 panic，
// 杜绝用公开默认密钥签发管理员令牌。dev/test 仍可回落到 DefaultSecret。
func RequireJWTSecret() string {
	secret := strings.TrimSpace(config.String("JWT_SECRET", ""))
	if secret != "" {
		return secret
	}
	env := strings.ToLower(strings.TrimSpace(config.String("APP_ENV", "")))
	if env == "prod" || env == "production" {
		panic("JWT_SECRET must be explicitly set in production environment")
	}
	return DefaultSecret
}

// IssuedAtTime 返回令牌签发时间；存量令牌无 iat 时返回零值。
// 零值早于任何封禁时间，因此封禁后旧令牌会被 UserBlockStore 拒绝——正是期望行为。
func (c *Claims) IssuedAtTime() time.Time {
	if c == nil || c.IssuedAt == nil {
		return time.Time{}
	}
	return c.IssuedAt.Time
}
