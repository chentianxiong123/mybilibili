package studio

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"mybilibili/pkg/imageutil"
)

type ExportTask struct {
	ID           string    `json:"id"`
	TaskKey      string    `json:"task_key"`
	TaskName     string    `json:"task_name"`
	UserID       int64     `json:"user_id"`
	ProjectID    string    `json:"project_id"`
	Status       string    `json:"status"`
	Progress     int32     `json:"progress"`
	Message      string    `json:"message"`
	OutputURL    string    `json:"output_url"`
	ErrorMessage string    `json:"error_message"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) CreateTask(ctx context.Context, userID int64, projectID string) (*ExportTask, error) {
	t := &ExportTask{UserID: userID, ProjectID: projectID, Status: "PENDING", Progress: 0}
	// Uses a simple UUID-like ID from the task number
	var id int64
	err := r.db.QueryRowContext(ctx,
		`INSERT INTO operation_tasks (task_key, task_type, task_name, target_type, target_id, status, operator_id)
		 VALUES ($1, 'studio_export', 'Studio Export', 'project', $2, 'PENDING', $3) RETURNING id`,
		"studio_"+projectID+"_"+itoa(time.Now().UnixNano()), projectID, userID).Scan(&id)
	if err != nil {
		return nil, err
	}
	t.ID = itoa(id)
	return t, nil
}

// GetTask 只返回归属当前 uid 的任务。operation_tasks 用 operator_id 保存创建者
// uid（schema 中没有 user_id 列），因此按 operator_id 过滤；查不到一律由上层返回 404。
func (r *Repository) GetTask(ctx context.Context, taskID string, userID int64) (*ExportTask, error) {
	t := &ExportTask{}
	var id int64
	err := r.db.QueryRowContext(ctx,
		`SELECT id, task_key, task_name, status, progress, message, error_message, created_at, updated_at
		 FROM operation_tasks WHERE id = $1 AND operator_id = $2`, taskID, userID).Scan(&id, &t.TaskKey, &t.TaskName, &t.Status, &t.Progress, &t.Message, &t.ErrorMessage, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		return nil, err
	}
	t.ID = itoa(id)
	return t, nil
}

// CancelTask 同样限定归属当前 uid；返回的 bool 表示是否真的命中并取消了任务，
// 让上层对"别人的任务 / 不存在的任务"统一返回 404，不泄露存在性。
func (r *Repository) CancelTask(ctx context.Context, taskID string, userID int64) (bool, error) {
	res, err := r.db.ExecContext(ctx,
		`UPDATE operation_tasks SET status = 'CANCELLED' WHERE id = $1 AND operator_id = $2 AND status = 'PENDING'`,
		taskID, userID)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

func itoa(n int64) string {
	if n == 0 {
		return "0"
	}
	s := ""
	for n > 0 {
		s = string(rune('0'+n%10)) + s
		n /= 10
	}
	return s
}

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) CreateTask(ctx context.Context, userID int64, projectID string) (*ExportTask, error) {
	return s.repo.CreateTask(ctx, userID, projectID)
}

func (s *Service) GetTask(ctx context.Context, taskID string, userID int64) (*ExportTask, error) {
	return s.repo.GetTask(ctx, taskID, userID)
}

func (s *Service) CancelTask(ctx context.Context, taskID string, userID int64) (bool, error) {
	return s.repo.CancelTask(ctx, taskID, userID)
}

func (s *Service) UploadAsset(ctx context.Context, userID, taskID int64, assetType, filename string, reader io.Reader) (string, error) {
	base := os.Getenv("STUDIO_DATA_DIR")
	if base == "" {
		base = "/tmp/studio-data"
	}
	dir := filepath.Join(base, "assets", fmt.Sprintf("u%d", userID))
	if err := os.MkdirAll(dir, 0o750); err != nil { //nolint:gosec // G703: 由 base+userID 构成
		return "", err
	}
	safeName := filepath.Base(filename)
	dst := filepath.Join(dir, fmt.Sprintf("%d_%s", time.Now().UnixNano(), safeName))
	f, err := os.Create(dst) //nolint:gosec // G703: safeName 经 filepath.Base 消毒
	if err != nil {
		return "", err
	}
	defer f.Close()
	_, err = io.Copy(f, reader)
	if err != nil {
		return "", err
	}
	f.Close()
	// compress image assets to WebP
	_, _ = imageutil.CompressAndReplace(dst)
	url := fmt.Sprintf("/assets/studio/u%d/%s", userID, filepath.Base(dst))
	_ = taskID
	_ = assetType
	return url, nil
}

var _ = context.Background
