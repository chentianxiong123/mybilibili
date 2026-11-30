package work

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestPipeline_FailedTaskNotMaskedByDone 回归 FINDING-020：
// 子任务 doTranscode 失败（空 SourceURL → 发 "failed"，status 6）后，process
// 不得再发 "done"（status 5）——否则前端最终看到的仍是成功状态，失败被掩盖。
func TestPipeline_FailedTaskNotMaskedByDone(t *testing.T) {
	mq := &mockSubscribeMQ{}
	p := NewPipeline(mq, nil, nil, nil, nil, nil, t.TempDir())

	task := ProcessMessage{
		ManuscriptID: 10,
		VideoID:      1,
		SourceURL:    "", // 空 → doTranscode 发 "failed"（status 6）
		ProcessType:  ProcessTypeTranscode,
		ProcessMode:  ProcessModeManualSingle,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// 直接调用 process（同包可访问 unexported）
	ok := p.process(ctx, task)

	require.NotEmpty(t, mq.published, "expected progress events")
	require.False(t, ok, "process must report failure to the caller")

	var sawFailed, sawDone bool
	for _, ev := range mq.published {
		var progress ProgressEvent
		if err := json.Unmarshal(ev.Payload, &progress); err != nil {
			continue
		}
		switch progress.Stage {
		case "failed":
			sawFailed = true
			assert.Equal(t, int32(6), progress.Status, "failed event must carry status 6")
		case "done":
			sawDone = true
		}
	}
	assert.True(t, sawFailed, "expected 'failed' event for empty source key")
	assert.False(t, sawDone, "no 'done' event may be emitted after a failure")
}
