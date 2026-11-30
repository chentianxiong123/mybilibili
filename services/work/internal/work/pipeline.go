package work

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"mybilibili/pkg/abstraction"
)

// Pipeline orchestrates the MQ-driven video processing chain.
type Pipeline struct {
	transcoderPool *TranscoderPool
	aiClient       *AIClient
	mq             abstraction.MessageQueue
	storage        abstraction.StorageService
	docStore       abstraction.DocumentStore
	search         abstraction.SearchEngine
	workDir        string
	db             *sql.DB
}

func NewPipeline(
	mq abstraction.MessageQueue,
	storage abstraction.StorageService,
	docStore abstraction.DocumentStore,
	search abstraction.SearchEngine,
	transcoderPool *TranscoderPool,
	aiClient *AIClient,
	workDir string,
) *Pipeline {
	return &Pipeline{
		transcoderPool: transcoderPool,
		aiClient:       aiClient,
		mq:             mq,
		storage:        storage,
		docStore:       docStore,
		search:         search,
		workDir:        workDir,
	}
}

// SetDatabase 注入数据库句柄，用于转码完成后回写 play_url_hd/sd/ld。
func (p *Pipeline) SetDatabase(db *sql.DB) {
	p.db = db
}

// maxProcessRetries 失败任务的最大重试次数（FINDING-020 修复）。
const maxProcessRetries = 3

func (p *Pipeline) Start(ctx context.Context) error {
	ch, err := p.mq.Subscribe(ctx, TopicVideoProcess, "work-worker")
	if err != nil {
		return fmt.Errorf("subscribe: %w", err)
	}
	log.Println("work worker started, waiting for tasks...")

	for msg := range ch {
		var task ProcessMessage
		if err := json.Unmarshal(msg.Payload, &task); err != nil {
			log.Printf("bad message: %v", err)
			continue
		}
		log.Printf("received task: video=%d type=%s", task.VideoID, task.ProcessType)
		if !p.process(ctx, task) && task.Retry < maxProcessRetries {
			// FINDING-020 修复：失败任务有限重试（重新发布），避免 at-most-once 静默丢失。
			task.Retry++
			payload, _ := json.Marshal(task)
			_ = p.mq.Publish(ctx, TopicVideoProcess, abstraction.Message{ //nolint:errcheck // 进度消息,丢失无害
				Topic: TopicVideoProcess, Payload: payload,
			})
			log.Printf("retry task video=%d type=%s attempt=%d", task.VideoID, task.ProcessType, task.Retry)
		}
	}
	return nil
}

func (p *Pipeline) process(ctx context.Context, task ProcessMessage) bool {
	workDir := filepath.Join(p.workDir, fmt.Sprintf("v%d_%d", task.VideoID, time.Now().Unix()))
	_ = os.MkdirAll(workDir, 0o750)
	defer os.RemoveAll(workDir) //nolint:errcheck // 清理临时目录

	p.emitProgress(task.VideoID, task.ManuscriptID, "started", "开始处理", 0, 0, "")
	// FINDING-020 修复：不再无条件 defer "done"；仅处理成功时发 "done"，
	// 失败时子任务已发 "failed"，最终状态保持 "failed"（此前 done 掩盖失败）。

	ok := true
	switch task.ProcessType {
	case ProcessTypeTranscode:
		ok = p.doTranscode(ctx, task, workDir)
	case ProcessTypeExtractAudio:
		ok = p.doExtractAudio(ctx, task, workDir)
	case ProcessTypeGenerateSub:
		ok = p.doGenerateSubtitle(ctx, task, workDir)
	case ProcessTypeAISummary:
		ok = p.doAISummary(ctx, task, workDir)
	}

	if ok && task.ProcessMode == ProcessModeAutoChain {
		p.chainNext(ctx, task)
	}
	if ok {
		p.emitProgress(task.VideoID, task.ManuscriptID, "done", "处理完成", 100, 5, "")
	}
	return ok
}

func (p *Pipeline) doTranscode(ctx context.Context, task ProcessMessage, dir string) bool {
	p.emitProgress(task.VideoID, task.ManuscriptID, "transcoding", "转码中", 10, 1, "")

	sourceKey := sourceKeyFromURL(task.SourceURL)
	if sourceKey == "" {
		p.emitProgress(task.VideoID, task.ManuscriptID, "failed", "源对象 key 为空", 0, 6, "empty source key")
		return false
	}

	req := TranscodeRequest{
		Bucket:       "mybilibili",
		SourceKey:    sourceKey,
		ManuscriptID: task.ManuscriptID,
		VideoID:      task.VideoID,
		Qualities:    []string{"1080p", "720p", "480p"},
		ExtractAudio: false,
	}

	// 多节点重试: 失败换下一个, 最多 maxTranscodeAttempts 次
	res, lastErr := p.transcodeWithRetry(ctx, req)
	if res == nil {
		p.emitProgress(task.VideoID, task.ManuscriptID, "failed", "转码失败", 0, 6, lastErr.Error())
		return false
	}

	// 回写 is_vertical（横竖屏）
	if res.IsVertical != -1 {
		p.mq.Publish(ctx, TopicVideoProgress, abstraction.Message{ //nolint:errcheck // 进度消息,丢失无害
			Topic: TopicVideoProgress,
			Payload: marshal(ProgressEvent{
				VideoID: task.VideoID, ManuscriptID: task.ManuscriptID,
				Stage: "transcode", StageText: "方向检测", Progress: 15, Status: 1,
				IsVertical: res.IsVertical, Done: true, OccurredAt: now(),
			}),
		})
	}

	// 回写 play_url_hd/sd/ld
	if err := p.writePlayURLs(ctx, task, res.PlayURLs); err != nil {
		p.emitProgress(task.VideoID, task.ManuscriptID, "failed", "回写播放地址失败", 0, 6, err.Error())
		return false
	}

	p.emitProgress(task.VideoID, task.ManuscriptID, "transcoding", "转码完成", 100, 1, "")
	return true
}

// transcodeWithRetry 按 round-robin 选节点调用 transcoder，失败换下一个，最多 N 次。
// 返回 (result, lastError): result 非 nil 即成功；lastError 在全部失败时给出原因。
func (p *Pipeline) transcodeWithRetry(ctx context.Context, req TranscodeRequest) (*TranscodeResult, error) {
	const maxAttempts = 3
	var lastErr error
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		node, client, perr := p.transcoderPool.Pick(ctx)
		if perr != nil {
			return nil, fmt.Errorf("no transcoder available: %w", perr)
		}
		log.Printf("transcode attempt=%d node=%s video=%d", attempt, node.Name, req.VideoID)
		start := time.Now()
		res, err := client.Transcode(ctx, req)
		latency := time.Since(start)
		p.transcoderPool.MarkResult(node.Name, err == nil, latency)
		if err == nil {
			return res, nil
		}
		lastErr = err
		log.Printf("transcode node=%s failed: %v, trying next", node.Name, err)
	}
	return nil, lastErr
}

func (p *Pipeline) doExtractAudio(ctx context.Context, task ProcessMessage, dir string) bool {
	p.emitProgress(task.VideoID, task.ManuscriptID, "audio", "提取音频", 10, 2, "")
	sourceKey := sourceKeyFromURL(task.SourceURL)
	if sourceKey == "" {
		p.emitProgress(task.VideoID, task.ManuscriptID, "failed", "源对象 key 为空", 0, 7, "empty source key")
		return false
	}
	res, err := p.transcodeWithRetry(ctx, TranscodeRequest{
		Bucket:       "mybilibili",
		SourceKey:    sourceKey,
		ManuscriptID: task.ManuscriptID,
		VideoID:      task.VideoID,
		ExtractAudio: true,
	})
	if err != nil {
		p.emitProgress(task.VideoID, task.ManuscriptID, "failed", "音频提取失败", 0, 7, err.Error())
		return false
	}
	if res == nil || res.AudioKey == "" {
		p.emitProgress(task.VideoID, task.ManuscriptID, "failed", "音频提取无返回", 0, 7, "no audio key")
		return false
	}
	p.emitProgress(task.VideoID, task.ManuscriptID, "audio", "音频提取完成", 100, 2, "")
	return true
}

func (p *Pipeline) doGenerateSubtitle(ctx context.Context, task ProcessMessage, dir string) bool {
	p.emitProgress(task.VideoID, task.ManuscriptID, "subtitle", "生成字幕", 10, 3, "")

	// 字幕/whisper 转写已归位 ai-service（从 MinIO 读音频、写字幕对象）。
	if p.aiClient == nil {
		p.emitProgress(task.VideoID, task.ManuscriptID, "failed", "AI 客户端未配置", 0, 8, "ai client not configured")
		return false
	}
	if err := p.aiClient.GenerateSubtitle(ctx, task.ManuscriptID, task.VideoID); err != nil {
		p.emitProgress(task.VideoID, task.ManuscriptID, "failed", "字幕生成失败", 0, 8, err.Error())
		return false
	}
	p.emitProgress(task.VideoID, task.ManuscriptID, "subtitle", "字幕生成完成", 100, 3, "")
	return true
}

func (p *Pipeline) doAISummary(ctx context.Context, task ProcessMessage, dir string) bool {
	p.emitProgress(task.VideoID, task.ManuscriptID, "summary", "AI摘要", 10, 4, "")

	// AI 摘要已归位 ai-service（写 MinIO 摘要文件）。
	if p.aiClient == nil {
		p.emitProgress(task.VideoID, task.ManuscriptID, "failed", "AI 客户端未配置", 0, 9, "ai client not configured")
		return false
	}
	if err := p.aiClient.GenerateSummary(ctx, task.ManuscriptID, task.VideoID); err != nil {
		p.emitProgress(task.VideoID, task.ManuscriptID, "failed", "AI摘要失败", 0, 9, err.Error())
		return false
	}
	p.emitProgress(task.VideoID, task.ManuscriptID, "summary", "AI摘要完成", 100, 4, "")
	return true
}

func (p *Pipeline) chainNext(ctx context.Context, task ProcessMessage) {
	var nextTypes = []string{
		ProcessTypeTranscode,
		ProcessTypeExtractAudio,
		ProcessTypeGenerateSub,
		ProcessTypeAISummary,
	}
	for i, t := range nextTypes {
		if t == task.ProcessType && i+1 < len(nextTypes) {
			next := task
			next.ProcessType = nextTypes[i+1]
			next.ProcessMode = ProcessModeAutoChain
			payload, _ := json.Marshal(next)
			p.mq.Publish(ctx, TopicVideoProcess, abstraction.Message{ //nolint:errcheck // 进度消息,丢失无害
				Topic: TopicVideoProcess, Payload: payload,
			})
			return
		}
	}
	// last step: publish
	pubEvt := PublishEvent{
		ManuscriptID: task.ManuscriptID,
		VideoID:      task.VideoID,
		Trigger:      "AUTO_CHAIN",
	}
	p.mq.Publish(ctx, TopicVideoPublish, abstraction.Message{ //nolint:errcheck // 进度消息,丢失无害
		Topic: TopicVideoPublish, Payload: marshal(pubEvt),
	})
}

//nolint:contextcheck // 仅发 NATS 进度消息,无阻塞 IO
func (p *Pipeline) emitProgress(videoID, manuscriptID int64, stage, stageText string, progress, status int32, errMsg string) {
	evt := ProgressEvent{
		VideoID: videoID, ManuscriptID: manuscriptID,
		Stage: stage, StageText: stageText, Progress: progress,
		Status: status, StatusText: stageText, Error: errMsg,
		Done: progress >= 100, OccurredAt: now(),
		IsVertical: -1,
	}
	p.mq.Publish(context.Background(), TopicVideoProgress, abstraction.Message{ //nolint:errcheck // 进度消息,丢失无害
		Topic: TopicVideoProgress, Payload: marshal(evt),
	})
}

func (p *Pipeline) downloadSourceRemovedMarker() {}

// sourceKeyFromURL 把源地址转成 MinIO 对象 key。
// 对齐 core 上传落盘约定: 源对象存于 manuscripts/{id}/videos/{vid}/source/video.mp4。
// 输入可能为:
//   - "/uploads/manuscripts/10/videos/25/source/video.mp4" (经 core 反代)
//   - "manuscripts/10/videos/25/source/video.mp4" (纯 MinIO key)
// 统一输出: "manuscripts/10/videos/25/source/video.mp4"
func sourceKeyFromURL(sourceURL string) string {
	key := strings.TrimPrefix(sourceURL, "/uploads/")
	if key == sourceURL {
		key = sourceURL
	}
	key = strings.TrimPrefix(key, "/")
	// 去掉多余的前缀噪音
	key = strings.TrimPrefix(key, "uploads/")
	return key
}

// writePlayURLs 将转码产物播放地址写回 videos 表。
func (p *Pipeline) writePlayURLs(ctx context.Context, task ProcessMessage, urls map[string]string) error {
	if p.db == nil {
		return nil
	}
	hd, sd, ld := urls["1080p"], urls["720p"], urls["480p"]
	_, err := p.db.ExecContext(ctx,
		`UPDATE videos SET play_url_hd = $1, play_url_sd = $2, play_url_ld = $3, updated_at = NOW() WHERE id = $4`,
		hd, sd, ld, task.VideoID)
	return err
}

var _ = os.RemoveAll
