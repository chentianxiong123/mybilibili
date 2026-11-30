package tracking

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestValidateEvents(t *testing.T) {
	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	valid := func() Event {
		return Event{
			Event:     EventPageView,
			Page:      "/",
			Props:     json.RawMessage(`{"ref":"home"}`),
			SessionID: "s-1",
		}
	}
	rfc := func(v time.Time) string { return v.Format(time.RFC3339) }

	t.Run("valid batch fills server fields", func(t *testing.T) {
		e := valid()
		e.Target = "home_card"
		got, err := validateEvents([]Event{e}, now, 42, "1.2.3.4", "Mozilla/5.0")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(got) != 1 {
			t.Fatalf("got %d events", len(got))
		}
		if got[0].UserID != 42 || got[0].IP != "1.2.3.4" || got[0].UserAgent != "Mozilla/5.0" {
			t.Fatalf("server fields not filled: %+v", got[0])
		}
		if !got[0].occurred.Equal(now) {
			t.Fatalf("occurred_at default = %v, want %v", got[0].occurred, now)
		}
	})

	t.Run("event whitelist", func(t *testing.T) {
		for _, ev := range []string{EventClick, EventImpression} {
			e := valid()
			e.Event = ev
			if _, err := validateEvents([]Event{e}, now, 0, "", ""); err != nil {
				t.Fatalf("%s rejected: %v", ev, err)
			}
		}
		e := valid()
		e.Event = "custom_hack"
		if _, err := validateEvents([]Event{e}, now, 0, "", ""); err == nil {
			t.Fatal("unexpected event type accepted")
		}
	})

	t.Run("time window", func(t *testing.T) {
		e := valid()
		e.OccurredAt = rfc(now.Add(4 * time.Minute))
		if _, err := validateEvents([]Event{e}, now, 0, "", ""); err != nil {
			t.Fatalf("4min future rejected: %v", err)
		}
		e.OccurredAt = rfc(now.Add(6 * time.Minute))
		if _, err := validateEvents([]Event{e}, now, 0, "", ""); err == nil {
			t.Fatal("6min future accepted")
		}
		e.OccurredAt = rfc(now.Add(-6 * 24 * time.Hour))
		if _, err := validateEvents([]Event{e}, now, 0, "", ""); err != nil {
			t.Fatalf("6 days old rejected: %v", err)
		}
		e.OccurredAt = rfc(now.Add(-8 * 24 * time.Hour))
		if _, err := validateEvents([]Event{e}, now, 0, "", ""); err == nil {
			t.Fatal("8 days old accepted")
		}
		e.OccurredAt = "not-a-date"
		if _, err := validateEvents([]Event{e}, now, 0, "", ""); err == nil {
			t.Fatal("invalid date accepted")
		}
	})

	t.Run("props limits", func(t *testing.T) {
		e := valid()
		e.Props = json.RawMessage(strings.Repeat("x", MaxPropsBytes+1))
		if _, err := validateEvents([]Event{e}, now, 0, "", ""); err == nil {
			t.Fatal("oversized props accepted")
		}
		e.Props = json.RawMessage(`[1,2]`)
		if _, err := validateEvents([]Event{e}, now, 0, "", ""); err == nil {
			t.Fatal("JSON array props accepted")
		}
		e.Props = json.RawMessage(`{"broken":`)
		if _, err := validateEvents([]Event{e}, now, 0, "", ""); err == nil {
			t.Fatal("invalid JSON props accepted")
		}
		e.Props = nil
		got, err := validateEvents([]Event{e}, now, 0, "", "")
		if err != nil || string(got[0].Props) != `{}` {
			t.Fatalf("empty props = %q, err=%v", got[0].Props, err)
		}
	})

	t.Run("batch and field limits", func(t *testing.T) {
		if _, err := validateEvents(nil, now, 0, "", ""); err == nil {
			t.Fatal("empty batch accepted")
		}
		batch := make([]Event, MaxBatchSize+1)
		for i := range batch {
			batch[i] = valid()
		}
		if _, err := validateEvents(batch, now, 0, "", ""); err == nil {
			t.Fatal("oversized batch accepted")
		}
		e := valid()
		e.Page = ""
		if _, err := validateEvents([]Event{e}, now, 0, "", ""); err == nil {
			t.Fatal("missing page accepted")
		}
		e = valid()
		e.Page = strings.Repeat("p", MaxPageLen+1)
		if _, err := validateEvents([]Event{e}, now, 0, "", ""); err == nil {
			t.Fatal("long page accepted")
		}
		e = valid()
		e.SessionID = strings.Repeat("s", MaxSessionLen+1)
		if _, err := validateEvents([]Event{e}, now, 0, "", ""); err == nil {
			t.Fatal("long session_id accepted")
		}
	})

	t.Run("server fields override client payload", func(t *testing.T) {
		// 客户端即使塞了 user_id，也只有 header 里的身份被采信。
		raw := []byte(`[{"event":"click","page":"/","user_id":999,"ip":"evil","user_agent":"evil"}]`)
		events, err := decodeEvents(raw)
		if err != nil {
			t.Fatal(err)
		}
		got, err := validateEvents(events, now, 0, "1.1.1.1", "real-ua")
		if err != nil {
			t.Fatal(err)
		}
		if got[0].UserID != 0 || got[0].IP != "1.1.1.1" || got[0].UserAgent != "real-ua" {
			t.Fatalf("client fields not ignored: %+v", got[0])
		}
	})
}

func TestDecodeEvents(t *testing.T) {
	tests := []struct {
		name    string
		body    string
		wantLen int
		wantErr bool
	}{
		{"bare array", `[{"event":"click","page":"/"}]`, 1, false},
		{"wrapped", `{"events":[{"event":"click","page":"/"},{"event":"page_view","page":"/x"}]}`, 2, false},
		{"empty", ``, 0, true},
		{"bad json", `{oops`, 0, true},
		{"missing events", `{"other":[]}`, 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := decodeEvents([]byte(tt.body))
			if (err != nil) != tt.wantErr {
				t.Fatalf("err=%v wantErr=%t", err, tt.wantErr)
			}
			if len(got) != tt.wantLen {
				t.Fatalf("got %d events, want %d", len(got), tt.wantLen)
			}
		})
	}
}

func TestTruncate(t *testing.T) {
	if got := truncate("abcdef", 3); got != "abc" {
		t.Fatalf("truncate = %q", got)
	}
	if got := truncate("abc", 10); got != "abc" {
		t.Fatalf("truncate = %q", got)
	}
}
