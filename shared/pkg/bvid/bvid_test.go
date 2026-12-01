package bvid

import (
	"strings"
	"testing"
)

func TestGenerateFormat(t *testing.T) {
	bv := Generate(12345)
	if !strings.HasPrefix(bv, "BV") {
		t.Fatalf("bvid 应以 BV 开头，got %q", bv)
	}
	if len(bv) != 14 {
		t.Fatalf("bvid 长度应为 14（BV+11 载荷+1 校验），got %d (%q)", len(bv), bv)
	}
	if !Validate(bv) {
		t.Fatalf("Generate 产物 Validate 应通过: %q", bv)
	}
}

func TestKnownVectorUnchanged(t *testing.T) {
	const want = "BVWRqAoUKLEbGi"
	if got := Generate(62); got != want {
		t.Fatalf("已知向量发生变化: got %q want %q", got, want)
	}
	if id, err := Decode(want); err != nil || id != 62 {
		t.Fatalf("已知向量解码失败: id=%d err=%v", id, err)
	}
}

func TestGenerateRejectsNegativeID(t *testing.T) {
	if bv := Generate(-1); bv != "" {
		t.Fatalf("负数 id 不应生成 bvid, got %q", bv)
	}
}

func TestRoundTrip(t *testing.T) {
	for _, id := range []int64{1, 2, 12345, 1 << 40, 99999999999, 1<<62 + 7} {
		bv := Generate(id)
		got, err := Decode(bv)
		if err != nil {
			t.Fatalf("Decode(%q) err: %v", bv, err)
		}
		if got != id {
			t.Fatalf("round-trip 失败 id=%d bvid=%q got=%d", id, bv, got)
		}
	}
}

func TestUniqueAndObfuscated(t *testing.T) {
	// 相邻 id 的 bvid 应不同（混淆生效）。
	b1, b2 := Generate(1000), Generate(1001)
	if b1 == b2 {
		t.Fatal("相邻 id 不应生成相同 bvid")
	}
	// 不应出现可读顺序（山寨感检查：非纯数字 + 无 0/O/I/l）。
	bv := Generate(1000)
	if strings.ContainsAny(bv, "0OIl") {
		t.Fatalf("bvid 含易误读字符: %q", bv)
	}
	if strings.Trim(bv[2:], "123456789") == "" {
		t.Fatalf("bvid 不应纯数字: %q", bv)
	}
}

func TestValidateRejectsBad(t *testing.T) {
	cases := []string{
		"", "BV", "BV1234567890", "X1234567890A", // 前缀错/长度错
		Generate(42)[:12], // 截断（缺校验位）
		"BV" + Generate(42)[2:] + "A", // 校验位改错
	}
	for _, c := range cases {
		if Validate(c) {
			t.Fatalf("应拒绝无效 bvid %q", c)
		}
	}
}

func TestDecodeRejectsChecksum(t *testing.T) {
	bv := Generate(777)
	if _, err := Decode(bv); err != nil {
		t.Fatalf("合法 bvid 解码失败: %v", err)
	}
	// 篡改一个载荷字符（非校验位）。
	bad := bv[:3] + string(flipChar(bv[3])) + bv[4:]
	if _, err := Decode(bad); err == nil {
		t.Fatalf("篡改后应校验失败: %q", bad)
	}
}

func flipChar(c byte) byte {
	for i := range alphabet {
		if alphabet[i] == c {
			return alphabet[(i+1)%len(alphabet)]
		}
	}
	return c
}
