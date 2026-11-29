package observability

import (
	"context"
	"errors"
	"net/http"
	"time"
)

// Server 是带安全超时的 HTTP 服务器封装。
//
// 直接用 http.ListenAndServe 会被 gosec G114 标记，且慢速攻击（Slowloris）
// 可长期占用连接。这里统一设置三档超时：
//
//	ReadHeaderTimeout  防 Slowloris（只给 5s 读 header）
//	ReadTimeout        整个请求读取上限
//	WriteTimeout       响应写出上限
//	IdleTimeout        keep-alive 空闲上限
type Server struct {
	httpSrv *http.Server
}

// NewServer 构造带超时的服务器。handler 为最终路由（已套中间件）。
func NewServer(addr string, handler http.Handler) *Server {
	return &Server{httpSrv: &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
	}}
}

// ListenAndServe 阻塞运行，返回非 http.ErrServerClosed 的错误。
func (s *Server) ListenAndServe() error {
	if err := s.httpSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// Shutdown 优雅关闭。
func (s *Server) Shutdown(ctx context.Context) error { return s.httpSrv.Shutdown(ctx) }