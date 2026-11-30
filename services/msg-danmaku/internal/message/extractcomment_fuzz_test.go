package message

import (
	"strings"
	"testing"
)

// TestExtractCommentText_InvalidUTF8 回归 FINDING-010：
// open 命中非 rune 对齐的字节时不得 panic，应返回空串。
func TestExtractCommentText_InvalidUTF8(t *testing.T) {
	// open="\x80" 命中 s="《" 的中间字节(0x80)；守卫越界后返回 ""。
	if got := extractCommentText("《", "\x80"); got != "" {
		t.Fatalf("非法 UTF-8 匹配应返回空串, got %q", got)
	}
	// 合法输入仍正常提取。
	if got := extractCommentText("赞了你的视频《测试》", "《"); got != "测试" {
		t.Fatalf("合法输入提取失败: %q", got)
	}
}

// FuzzExtractCommentText 穷尽任意输入：extractCommentText 永不 panic，
// 且成功提取的内容必须是归一化输入的子串。panic 会让 fuzz 测试直接失败。
func FuzzExtractCommentText(f *testing.F) {
	f.Add("赞了你的视频《测试》", "《")
	f.Add("赞了你的评论\"你好\"", "\"")
	f.Add("无匹配文本", "《")
	f.Add("", "《")
	f.Add("《未闭合", "《")
	f.Fuzz(func(t *testing.T, s, open string) {
		out := extractCommentText(s, open)
		if out != "" {
			normalized := string([]rune(s))
			if !strings.Contains(normalized, out) {
				t.Fatalf("out %q is not a substring of normalized input %q (s=%q open=%q)", out, normalized, s, open)
			}
		}
	})
}
