package manuscript

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestUploadComplete_PlayURLExtraction 回归 FINDING-021：
// 直接调用生产函数 playURLFromVideosJSON（handleUploadComplete 也用它），
// 断言 video_url 为空字符串时不得覆盖已有的有效 url，避免误报
// "no playable video source"。
func TestUploadComplete_PlayURLExtraction(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"仅url", `[{"url":"/uploads/m/1/videos/1/source/video.mp4"}]`, "/uploads/m/1/videos/1/source/video.mp4"},
		{"url+空video_url", `[{"url":"/uploads/m/1/videos/1/source/video.mp4","video_url":""}]`, "/uploads/m/1/videos/1/source/video.mp4"},
		{"video_url优先", `[{"url":"/u/a.mp4","video_url":"/u/b.mp4"}]`, "/u/b.mp4"},
		{"仅空video_url", `[{"video_url":""}]`, ""},
		{"非法JSON", `not-json`, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, playURLFromVideosJSON(tc.in))
		})
	}
}
