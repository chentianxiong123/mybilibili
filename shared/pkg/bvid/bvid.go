// Package bvid 实现 B 站风格视频 ID：BV 号（base58 + 混淆 + 校验，可逆）。
//
// 设计（对齐 B 站 bvid）：
//   - 内部保留自增 id（videos.id），对外暴露 bvid（BV 号）。
//   - bvid = "BV" + 11 位 base58(混淆(id)) + 1 位校验，共 14 字符。
//   - 可逆：Decode(bvid) 能解回内部 id（B 站 bvid 同构）。
//   - 混淆用 XOR 盐 + 奇数乘法（模 2^64，可逆），防止顺序枚举；base58 去 0/O/I/l 防误读。
package bvid

import (
	"errors"
	"math"
	"strings"
)

// Prefix 是 BV 号固定前缀。
const Prefix = "BV"

// alphabet 是 base58 字符集（去 0/O/I/l，防误读）。
const alphabet = "123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz"

const (
	// salt 是 XOR 混淆盐（可逆）。
	salt = uint64(0x9E3779B97F4A7C15)
	// mul 是奇数乘子（模 2^64 可逆）。
	mul = uint64(0x5851F42D4C957F2D)
	// mulInv 是 mul 的模 2^64 乘法逆（mul*mulInv ≡ 1 mod 2^64）。
	mulInv = uint64(0xC097EF87329E28A5)
	// payloadLen 是编码载荷长度（不含前缀与校验位）。58^11 > 2^64，可完整编码 64 位。
	payloadLen = 11
	// alphabetIdx 快速查表（byte -> index, -1 无效）。
)

var alphabetIdx [256]int

func init() {
	for i := range alphabetIdx {
		alphabetIdx[i] = -1
	}
	for i := 0; i < len(alphabet); i++ {
		alphabetIdx[alphabet[i]] = i
	}
}

// ErrInvalid 表示 bvid 格式/校验错误。
var ErrInvalid = errors.New("bvid: 无效的 BV 号")

// Generate 从内部自增 id 生成 bvid（可逆）。
func Generate(id int64) string {
	if id < 0 {
		return ""
	}
	x := uint64(id) // #nosec G115 -- 上方已拒绝负数，转换不会溢出。
	x ^= salt
	x *= mul
	// 变长 base58，左补 '1' 到 payloadLen 位。
	buf := make([]byte, payloadLen)
	for i := payloadLen - 1; i >= 0; i-- {
		buf[i] = alphabet[x%58]
		x /= 58
	}
	payload := string(buf)
	// 校验位：各字符索引加权求和 mod 58。
	chk := checksum(payload)
	return Prefix + payload + string(alphabet[chk])
}

// Decode 从 bvid 解回内部 id。校验失败返回 ErrInvalid。
func Decode(bv string) (int64, error) {
	if len(bv) != 2+payloadLen+1 || !strings.HasPrefix(bv, Prefix) {
		return 0, ErrInvalid
	}
	payload := bv[2 : 2+payloadLen]
	chk := bv[len(bv)-1]
	if alphabetIdx[chk] < 0 || checksum(payload) != alphabetIdx[chk] {
		return 0, ErrInvalid
	}
	var x uint64
	for i := 0; i < len(payload); i++ {
		idx := alphabetIdx[payload[i]]
		if idx < 0 {
			return 0, ErrInvalid
		}
		x = x*58 + uint64(idx)
	}
	x *= mulInv
	x ^= salt
	if x > math.MaxInt64 {
		return 0, ErrInvalid
	}
	return int64(x), nil // #nosec G115 -- 上方已限制 x 不超过 math.MaxInt64。
}

// Validate 检查 bvid 是否合法（格式 + 校验位）。
func Validate(bv string) bool {
	_, err := Decode(bv)
	return err == nil
}

// checksum 计算载荷校验索引。
func checksum(payload string) int {
	var s int
	for i := 0; i < len(payload); i++ {
		s += alphabetIdx[payload[i]] * (i + 1)
	}
	return s % 58
}
