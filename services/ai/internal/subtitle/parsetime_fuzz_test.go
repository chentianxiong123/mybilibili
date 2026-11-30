package subtitle

import "testing"

// TestParseTime_OverflowRejected 回归 FINDING-011：
// 超大小时值必须返回错误（而不是 int64 溢出得到负时长）。
func TestParseTime_OverflowRejected(t *testing.T) {
	d, err := parseTime("8000000::")
	if err == nil {
		t.Fatalf("parseTime(\"8000000::\") 应返回错误，得到 d=%v err=nil", d)
	}
	if d != 0 {
		t.Fatalf("出错时应返回零时长，得到 d=%v", d)
	}
}

// FuzzParseTime 穷尽任意输入：err==nil 时 duration 必须非负（不再容忍回绕负值）。
func FuzzParseTime(f *testing.F) {
	f.Add("00:00:01,000")
	f.Add("01:02:03.456")
	f.Add("0:0:0")
	f.Add("bad")
	f.Add("")
	f.Fuzz(func(t *testing.T, s string) {
		d, err := parseTime(s)
		if err == nil && d < 0 {
			t.Fatalf("parseTime(%q) returned negative duration %v with nil error", s, d)
		}
	})
}

// FuzzParseTimeRange 穷尽任意输入：不得 panic；成功时必须 end > start。
func FuzzParseTimeRange(f *testing.F) {
	f.Add("00:00:01,000 --> 00:00:02,000")
	f.Add("bad --> worse")
	f.Add("")
	f.Fuzz(func(t *testing.T, s string) {
		start, end, err := parseTimeRange(s)
		if err == nil && end <= start {
			t.Fatalf("parseTimeRange(%q) returned end=%v <= start=%v with nil error", s, end, start)
		}
	})
}
