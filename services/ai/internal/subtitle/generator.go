package subtitle

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"strings"
	"time"

	"mybilibili/pkg/abstraction"
)

// WhisperGenerator 从 MinIO 取已提取的音频 -> 调 Cloudflare Whisper -> 生成字幕对象入库。
// 承接原 work-service 的 whisper 逻辑（work 不再接触 ffmpeg/音频）。
type WhisperGenerator struct {
	repo    *Repository
	storage abstraction.StorageService
	httpc   *http.Client
}

func NewWhisperGenerator(repo *Repository, storage abstraction.StorageService) *WhisperGenerator {
	return &WhisperGenerator{
		repo:    repo,
		storage: storage,
		httpc:   &http.Client{Timeout: 300 * time.Second},
	}
}

// audioKey 与 transcoder-service 提取音频的落盘 key 对齐。
func audioKey(manuscriptID, videoID int64) string {
	return fmt.Sprintf("manuscripts/%d/videos/%d/audio/audio.mp3", manuscriptID, videoID)
}

// GenerateFromAudio 读取 MinIO 音频 -> whisper 转写 -> 写一个字幕对象（source=whisper, status=1）。
// 返回字幕 ID 与转写 cue 列表。
func (g *WhisperGenerator) GenerateFromAudio(ctx context.Context, manuscriptID, videoID int64) (string, []map[string]interface{}, error) {
	rc, err := g.storage.Get(ctx, "mybilibili", audioKey(manuscriptID, videoID))
	if err != nil {
		return "", nil, fmt.Errorf("subtitle: get audio: %w", err)
	}
	audioData, err := io.ReadAll(rc)
	defer rc.Close() //nolint:errcheck // defer 关闭,忽略返回
	if err != nil {
		return "", nil, fmt.Errorf("subtitle: read audio: %w", err)
	}

	cues, err := callWhisperAPI(ctx, audioData, g.httpc)
	if err != nil {
		return "", nil, err
	}
	cuesJSON, _ := json.Marshal(cues)

	st := &Subtitle{
		VideoID:      videoID,
		Language:     "zh-CN",
		LanguageName: "中文",
		Format:       "json",
		Content:      string(cuesJSON),
		IsDefault:    true,
		Status:       1,
		Source:       "whisper",
	}
	id, err := g.repo.Create(ctx, st)
	if err != nil {
		return "", nil, fmt.Errorf("subtitle: save: %w", err)
	}
	return id, cues, nil
}

// callWhisperAPI 根据环境变量选择 whisper 后端：
//   - WHISPER_API_URL: OpenAI 兼容端点（cf-whisper-worker / 本地 whisper 等）
//   - CLOUDFLARE_AI_ACCOUNT_ID + CLOUDFLARE_AI_API_TOKEN: Cloudflare Workers AI 直连
//   - 都没配置: 返回占位 cue（便于无密钥环境跑通链路）
func callWhisperAPI(ctx context.Context, audioData []byte, httpc *http.Client) ([]map[string]interface{}, error) {
	if apiURL := os.Getenv("WHISPER_API_URL"); apiURL != "" {
		return callWhisperOpenAI(ctx, audioData, httpc, apiURL)
	}
	if accountID := os.Getenv("CLOUDFLARE_AI_ACCOUNT_ID"); accountID != "" {
		return callWhisperCloudflare(ctx, audioData, httpc, accountID, os.Getenv("CLOUDFLARE_AI_API_TOKEN"))
	}
	return []map[string]interface{}{
		{"index": 1, "startTime": 0.0, "endTime": 1.0, "text": "..."},
	}, nil
}

// callWhisperOpenAI 调用 OpenAI 兼容的 /v1/audio/transcriptions 端点。
// 兼容 cf-whisper-worker、本地 faster-whisper-server 等。
func callWhisperOpenAI(ctx context.Context, audioData []byte, httpc *http.Client, apiURL string) ([]map[string]interface{}, error) {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	fw, err := w.CreateFormFile("file", "audio.mp3")
	if err != nil {
		return nil, fmt.Errorf("create form file: %w", err)
	}
	if _, err := fw.Write(audioData); err != nil {
		return nil, fmt.Errorf("write audio data: %w", err)
	}
	_ = w.WriteField("model", "whisper-1")
	_ = w.Close() // 必须在 NewRequest 前关闭以写完整 body

	req, err := http.NewRequestWithContext(ctx, "POST", apiURL, &buf)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", w.FormDataContentType())

	resp, err := httpc.Do(req)
	if err != nil {
		return nil, fmt.Errorf("api request: %w", err)
	}
	defer resp.Body.Close() //nolint:errcheck // defer 关闭/回滚

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("whisper api status %d: %s", resp.StatusCode, string(body))
	}

	var result struct {
		Text string `json:"text"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("parse response: %w", err)
	}

	text := strings.TrimSpace(result.Text)
	if text == "" {
		return nil, fmt.Errorf("whisper returned empty text")
	}

	return []map[string]interface{}{
		{"index": 1, "startTime": 0.0, "endTime": 0.0, "text": text},
	}, nil
}

// callWhisperCloudflare 直连 Cloudflare Workers AI 的 whisper 接口。
func callWhisperCloudflare(ctx context.Context, audioData []byte, httpc *http.Client, accountID, apiToken string) ([]map[string]interface{}, error) {
	if apiToken == "" {
		return []map[string]interface{}{
			{"index": 1, "startTime": 0.0, "endTime": 1.0, "text": "..."},
		}, nil
	}

	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	fw, err := w.CreateFormFile("file", "audio.mp3")
	if err != nil {
		return nil, fmt.Errorf("create form file: %w", err)
	}
	if _, err := fw.Write(audioData); err != nil {
		return nil, fmt.Errorf("write audio data: %w", err)
	}
	_ = w.Close() // 必须在 NewRequest 前关闭以写完整 body

	url := fmt.Sprintf("https://api.cloudflare.com/client/v4/accounts/%s/ai/run/@cf/openai/whisper", accountID)
	req, err := http.NewRequestWithContext(ctx, "POST", url, &buf)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+apiToken)
	req.Header.Set("Content-Type", w.FormDataContentType())

	resp, err := httpc.Do(req)
	if err != nil {
		return nil, fmt.Errorf("api request: %w", err)
	}
	defer resp.Body.Close() //nolint:errcheck // defer 关闭/回滚

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("api status %d: %s", resp.StatusCode, string(body))
	}

	var whisperResp struct {
		Success bool `json:"success"`
		Result  struct {
			Text     string `json:"text"`
			Segments []struct {
				ID    int     `json:"id"`
				Start float64 `json:"start"`
				End   float64 `json:"end"`
				Text  string  `json:"text"`
			} `json:"segments"`
		} `json:"result"`
	}
	if err := json.Unmarshal(body, &whisperResp); err != nil {
		return nil, fmt.Errorf("parse response: %w", err)
	}
	if !whisperResp.Success {
		return nil, fmt.Errorf("whisper API returned success=false: %s", string(body))
	}

	cues := make([]map[string]interface{}, 0, len(whisperResp.Result.Segments))
	for _, seg := range whisperResp.Result.Segments {
		cues = append(cues, map[string]interface{}{
			"index":     seg.ID + 1,
			"startTime": seg.Start,
			"endTime":   seg.End,
			"text":      strings.TrimSpace(seg.Text),
		})
	}
	return cues, nil
}