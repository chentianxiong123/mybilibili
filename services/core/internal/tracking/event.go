// Package tracking 接收前端埋点（PV / 点击 / 曝光）并落库。
//
// 设计边界：
//   - 只做「接收 → 校验 → 限额 → 批量写」，不推断业务行为（view_count/watch-history 仍由业务 API 负责）；
//   - 所有不可信输入（事件类型、页面、props、时间）在入库前白名单化/限长；
//   - user_id / IP / UA 一律服务端补齐，不信任请求体。
package tracking

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

const (
	EventPageView   = "page_view"
	EventClick      = "click"
	EventImpression = "impression"

	// MaxBatchSize 单批事件上限，防止一次请求塞入海量事件打爆 DB。
	MaxBatchSize = 50
	// MaxPropsBytes 单事件 props 序列化后的字节上限（4 KiB）。
	MaxPropsBytes = 4096
	// MaxBodyBytes 整个请求体上限 = 50 * 4KiB + 字段开销，留一倍余量。
	MaxBodyBytes = 512 * 1024

	MaxPageLen    = 255
	MaxTargetLen  = 255
	MaxSessionLen = 128
	MaxIPLen      = 64
	MaxUALen      = 512

	MaxFutureSkew = 5 * time.Minute
	MaxEventAge   = 7 * 24 * time.Hour
)

var allowedEvents = map[string]bool{
	EventPageView:   true,
	EventClick:      true,
	EventImpression: true,
}

// Event 是单条埋点事件。OccurredAt 用字符串承接，避免 time.Time 的零值
// 把「客户端没传」误判成公元 1 年（那会被当成过期事件直接拒掉）。
type Event struct {
	Event      string          `json:"event"`
	Page       string          `json:"page"`
	Target     string          `json:"target,omitempty"`
	Props      json.RawMessage `json:"props,omitempty"`
	SessionID  string          `json:"session_id"`
	OccurredAt string          `json:"occurred_at"`

	// 以下字段由服务端填充，客户端传什么都覆盖掉。
	UserID    int64  `json:"-"`
	IP        string `json:"-"`
	UserAgent string `json:"-"`

	occurred time.Time
}

// decodeEvents 同时兼容裸数组（SDK 使用）与 {"events":[...]} 包装（curl 验证方便）。
func decodeEvents(body []byte) ([]Event, error) {
	if len(strings.TrimSpace(string(body))) == 0 {
		return nil, errors.New("empty body")
	}
	var arr []Event
	if err := json.Unmarshal(body, &arr); err == nil {
		return arr, nil
	}
	var wrapped struct {
		Events []Event `json:"events"`
	}
	if err := json.Unmarshal(body, &wrapped); err != nil {
		return nil, errors.New("invalid json")
	}
	if wrapped.Events == nil {
		return nil, errors.New("missing events")
	}
	return wrapped.Events, nil
}

// validateEvents 对整批事件做白名单/限长/时间窗校验，并填充服务端字段。
// 任一条非法则整批 400：埋点是尽力而为的旁路数据，宁可丢一批也不要脏数据入库。
func validateEvents(events []Event, now time.Time, userID int64, ip, ua string) ([]Event, error) {
	if len(events) == 0 {
		return nil, errors.New("empty events")
	}
	if len(events) > MaxBatchSize {
		return nil, fmt.Errorf("batch too large: max %d events", MaxBatchSize)
	}
	out := make([]Event, 0, len(events))
	for i, e := range events {
		if !allowedEvents[e.Event] {
			return nil, fmt.Errorf("event[%d]: unsupported event type", i)
		}
		e.Page = strings.TrimSpace(e.Page)
		if e.Page == "" {
			return nil, fmt.Errorf("event[%d]: page required", i)
		}
		if len(e.Page) > MaxPageLen {
			return nil, fmt.Errorf("event[%d]: page too long", i)
		}
		if len(e.Target) > MaxTargetLen {
			return nil, fmt.Errorf("event[%d]: target too long", i)
		}
		if len(e.SessionID) > MaxSessionLen {
			return nil, fmt.Errorf("event[%d]: session_id too long", i)
		}
		if len(e.Props) > MaxPropsBytes {
			return nil, fmt.Errorf("event[%d]: props exceeds %d bytes", i, MaxPropsBytes)
		}
		// props 必须是 JSON 对象（-array/标量一律拒绝），空值补 {}。
		if len(strings.TrimSpace(string(e.Props))) == 0 {
			e.Props = json.RawMessage(`{}`)
		} else {
			var obj map[string]json.RawMessage
			if err := json.Unmarshal(e.Props, &obj); err != nil {
				return nil, fmt.Errorf("event[%d]: props must be a JSON object", i)
			}
		}
		occurred := now
		if strings.TrimSpace(e.OccurredAt) != "" {
			parsed, err := time.Parse(time.RFC3339Nano, e.OccurredAt)
			if err != nil {
				return nil, fmt.Errorf("event[%d]: occurred_at must be RFC3339", i)
			}
			occurred = parsed
		}
		if occurred.After(now.Add(MaxFutureSkew)) {
			return nil, fmt.Errorf("event[%d]: occurred_at too far in the future", i)
		}
		if occurred.Before(now.Add(-MaxEventAge)) {
			return nil, fmt.Errorf("event[%d]: occurred_at too old", i)
		}
		e.occurred = occurred
		e.UserID = userID
		e.IP = truncate(ip, MaxIPLen)
		e.UserAgent = truncate(ua, MaxUALen)
		out = append(out, e)
	}
	return out, nil
}

func truncate(s string, max int) string {
	if len(s) > max {
		return s[:max]
	}
	return s
}
