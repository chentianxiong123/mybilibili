package clients

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"

	"mybilibili/pkg/auth"
)

// HTTPProfileRecorder 通过 HTTP 调用 search-service 的 profile/record/ 端点记录用户行为。
// 当 interaction 发生点赞/收藏/观看时，异步记录用户画像用于推荐算法。
//
// 身份传递方式：必须带 Bearer（与各服务同一 JWT_SECRET 签发），由对端的
// IdentityMiddleware 验签后重建 X-User-Id。不能直接塞 X-User-Id 头——该头
// 对下游而言是不可信输入，IdentityMiddleware 会无条件丢弃。
type HTTPProfileRecorder struct {
	baseURL string
	client  *http.Client
	jwt     *auth.JWT
}

func NewHTTPProfileRecorder() *HTTPProfileRecorder {
	addr := os.Getenv("SEARCH_SERVICE_ADDR")
	if addr == "" {
		addr = "http://127.0.0.1:8084"
	}
	// 配置里是 k8s Service DNS（search:8084），无 scheme 时 http.NewRequest
	// 会拼成 "search:8084/api/..." 并报 unsupported protocol scheme。
	// 统一补 http:// —— 集群内明文，不对外暴露。
	if !strings.Contains(addr, "://") {
		addr = "http://" + addr
	}
	return &HTTPProfileRecorder{
		baseURL: addr,
		client:  &http.Client{},
		jwt:     auth.JWTFromEnv(),
	}
}

func (r *HTTPProfileRecorder) RecordWatch(ctx context.Context, userID, categoryID int64, tags []string, duration int64) error {
	return r.record(ctx, "watch", userID, categoryID, tags, duration)
}

func (r *HTTPProfileRecorder) RecordLike(ctx context.Context, userID, categoryID int64, tags []string) error {
	return r.record(ctx, "like", userID, categoryID, tags, 0)
}

func (r *HTTPProfileRecorder) RecordCollect(ctx context.Context, userID, categoryID int64, tags []string) error {
	return r.record(ctx, "collect", userID, categoryID, tags, 0)
}

func (r *HTTPProfileRecorder) record(ctx context.Context, action string, userID, categoryID int64, tags []string, duration int64) error {
	body, _ := json.Marshal(map[string]interface{}{
		"categoryId":      categoryID,
		"tags":            tags,
		"durationSeconds": duration,
	})
	req, _ := http.NewRequestWithContext(ctx, "POST", fmt.Sprintf("%s/api/v1/profile/record/%s", r.baseURL, action), bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if r.jwt != nil {
		if tok, err := r.jwt.Generate(userID); err == nil {
			req.Header.Set("Authorization", "Bearer "+tok)
		}
	}
	resp, err := r.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close() //nolint:errcheck // defer 关闭,忽略返回
	return nil
}
