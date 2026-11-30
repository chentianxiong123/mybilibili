package social

import (
	"sync"
)

// 生产环境里前端观看上报走 SocialHandler 的 POST /api/v1/watch-history，
// 而不是 gRPC AddWatchHistory。core 的 main.go 已经通过
// InteractionService.SetProfileRecorder 注入了 recorder；这里复用同一次注入，
// 让 HTTP 观看路径也能记录画像，避免改动 main.go / manuscript 包。
var (
	watchRecorderMu sync.RWMutex
	watchRecorder   ProfileRecorder
)

func setWatchRecorder(pr ProfileRecorder) {
	watchRecorderMu.Lock()
	defer watchRecorderMu.Unlock()
	watchRecorder = pr
}

func getWatchRecorder() ProfileRecorder {
	watchRecorderMu.RLock()
	defer watchRecorderMu.RUnlock()
	return watchRecorder
}
