package user

import (
	"context"
	"database/sql"
	"time"

	pb "mybilibili/pkg/pb"
)

type User struct {
	ID             int64
	Username       string
	Password       string
	Nickname       string
	Email          string
	Avatar         string
	Level          int32
	Experience     int64
	Signature      string
	Bio            string
	FollowerCount  int32
	FollowingCount int32
	LikedCount     int32
	Status         int32
	CoinCount      int32
	Gender         int32
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(ctx context.Context, u *User) (int64, error) {
	var id int64
	err := r.db.QueryRowContext(ctx,
		`INSERT INTO users (username, password, nickname, email) VALUES ($1, $2, $3, $4) RETURNING id`,
		u.Username, u.Password, u.Nickname, u.Email,
	).Scan(&id)
	return id, err
}

func (r *Repository) FindByUsername(ctx context.Context, username string) (*User, error) {
	u := &User{}
	err := r.db.QueryRowContext(ctx,
		`SELECT id, username, password, nickname, COALESCE(email,''), COALESCE(avatar,''), level, COALESCE(experience,0), COALESCE(signature,''), COALESCE(bio,''), COALESCE(follower_count,0), COALESCE(following_count,0), COALESCE(liked_count,0), status, COALESCE(coin_count,0), COALESCE(gender,0), created_at, updated_at FROM users WHERE username = $1`,
		username,
	).Scan(&u.ID, &u.Username, &u.Password, &u.Nickname, &u.Email, &u.Avatar, &u.Level, &u.Experience, &u.Signature, &u.Bio, &u.FollowerCount, &u.FollowingCount, &u.LikedCount, &u.Status, &u.CoinCount, &u.Gender, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return u, nil
}

func (r *Repository) FindByNickname(ctx context.Context, nickname string) (*User, error) {
	u := &User{}
	err := r.db.QueryRowContext(ctx,
		`SELECT id, username, password, nickname, COALESCE(email,''), COALESCE(avatar,''), level, COALESCE(experience,0), COALESCE(signature,''), COALESCE(bio,''), COALESCE(follower_count,0), COALESCE(following_count,0), COALESCE(liked_count,0), status, COALESCE(coin_count,0), COALESCE(gender,0), created_at, updated_at FROM users WHERE nickname = $1 AND nickname != ''`,
		nickname,
	).Scan(&u.ID, &u.Username, &u.Password, &u.Nickname, &u.Email, &u.Avatar, &u.Level, &u.Experience, &u.Signature, &u.Bio, &u.FollowerCount, &u.FollowingCount, &u.LikedCount, &u.Status, &u.CoinCount, &u.Gender, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return u, nil
}

func (r *Repository) FindByID(ctx context.Context, id int64) (*User, error) {
	u := &User{}
	err := r.db.QueryRowContext(ctx,
		`SELECT id, username, password, nickname, COALESCE(email,''), COALESCE(avatar,''), level, COALESCE(experience,0), COALESCE(signature,''), COALESCE(bio,''), COALESCE(follower_count,0), COALESCE(following_count,0), COALESCE(liked_count,0), status, COALESCE(coin_count,0), COALESCE(gender,0), created_at, updated_at FROM users WHERE id = $1`,
		id,
	).Scan(&u.ID, &u.Username, &u.Password, &u.Nickname, &u.Email, &u.Avatar, &u.Level, &u.Experience, &u.Signature, &u.Bio, &u.FollowerCount, &u.FollowingCount, &u.LikedCount, &u.Status, &u.CoinCount, &u.Gender, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return u, nil
}

func (r *Repository) ToPB(u *User) *pb.GetUserResponse {
	return &pb.GetUserResponse{
		UserId:    u.ID,
		Username:  u.Username,
		Nickname:  u.Nickname,
		Email:     u.Email,
		Avatar:    u.Avatar,
		Level:     u.Level,
		CreatedAt: u.CreatedAt.Format(time.RFC3339),
	}
}

// UpdatePasswordByID 更新用户密码（供登录后的存量哈希升级使用）。
func (r *Repository) UpdatePasswordByID(ctx context.Context, id int64, hash string) error {
	_, err := r.db.ExecContext(ctx, `UPDATE users SET password = $1 WHERE id = $2`, hash, id)
	return err
}

// FindValidEmailCode 查找未使用且未过期的邮箱验证码，返回其 ID。
func (r *Repository) FindValidEmailCode(ctx context.Context, identifier, code string) (int64, error) {
	var id int64
	err := r.db.QueryRowContext(ctx,
		`SELECT id FROM verification_codes
		 WHERE identifier = $1 AND code_type = 'email_code' AND code_value = $2 AND used = 0
		  AND expires_at > NOW() ORDER BY expires_at DESC LIMIT 1`,
		identifier, code).Scan(&id)
	return id, err
}

// MarkEmailCodeUsed 将验证码标记为已使用（一次性）。
func (r *Repository) MarkEmailCodeUsed(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, `UPDATE verification_codes SET used = 1 WHERE id = $1`, id)
	return err
}
