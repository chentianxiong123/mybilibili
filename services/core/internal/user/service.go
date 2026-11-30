package user

import (
	"context"
	"database/sql"
	stderrors "errors"
	"fmt"
	"time"

	"mybilibili/pkg/abstraction"
	"mybilibili/pkg/auth"
	"mybilibili/pkg/errors"
	pb "mybilibili/pkg/pb"
)

type Service struct {
	repo       *Repository
	jwt        *auth.JWT
	cacheStore abstraction.CacheStore
}

func NewService(repo *Repository, jwtSecret string) *Service {
	return &Service{
		repo: repo,
		jwt:  auth.NewJWT(jwtSecret),
	}
}

func (s *Service) SetCacheStore(cs abstraction.CacheStore) {
	s.cacheStore = cs
}

func (s *Service) Register(ctx context.Context, req *pb.RegisterRequest) (*pb.RegisterResponse, error) {
	if req.Username == "" || req.Password == "" {
		return nil, errors.ErrInvalidArgument("username and password required")
	}

	hash, err := HashPassword(req.Password)
	if err != nil {
		return nil, errors.ErrInternal("password hashing failed")
	}
	user := &User{
		Username: req.Username,
		Password: hash,
		Nickname: req.Nickname,
		Email:    req.Email,
	}
	if user.Nickname == "" {
		user.Nickname = user.Username
	}

	if _, err := s.repo.FindByNickname(ctx, user.Nickname); err == nil {
		return nil, errors.ErrAlreadyExists("nickname already exists")
	}

	id, err := s.repo.Create(ctx, user)
	if err != nil {
		return nil, errors.ErrAlreadyExists("username already exists")
	}
	// 新注册用户默认启用（数据库 schema 默认 0，注册即启用）
	_, _ = s.repo.db.ExecContext(ctx, `UPDATE users SET status=1 WHERE id=$1`, id)

	token, err := s.jwt.Generate(id)
	if err != nil {
		return nil, errors.ErrInternal("token generation failed")
	}

	return &pb.RegisterResponse{UserId: id, Token: token}, nil
}

func (s *Service) Login(ctx context.Context, req *pb.LoginRequest) (*pb.LoginResponse, error) {
	if req.Username == "" || req.Password == "" {
		return nil, errors.ErrInvalidArgument("username and password required")
	}

	user, err := s.repo.FindByUsername(ctx, req.Username)
	if err != nil {
		if stderrors.Is(err, sql.ErrNoRows) {
			_ = s.recordLoginFailure(ctx, 0)
			return nil, errors.ErrNotFound("user not found")
		}
		return nil, errors.ErrInternal("database error")
	}

	if user.Status != 1 {
		return nil, errors.ErrUnauthenticated("account is disabled")
	}

	if s.cacheStore != nil {
		lockKey := fmt.Sprintf("login:fail:%d:lock", user.ID)
		locked, _ := s.cacheStore.Exists(ctx, lockKey)
		if locked {
			return nil, errors.ErrUnauthenticated("account locked due to too many login attempts, try again later")
		}
	}

	ok, needUpgrade := VerifyPassword(user.Password, req.Password)
	if !ok {
		_ = s.recordLoginFailure(ctx, user.ID)
		return nil, errors.ErrUnauthenticated("invalid password")
	}
	// 存量 sha256 用户：登录成功后静默升级为 bcrypt（失败不影响本次登录）。
	if needUpgrade {
		if upgraded, err := HashPassword(req.Password); err == nil {
			_ = s.repo.UpdatePasswordByID(ctx, user.ID, upgraded)
		}
	}

	if s.cacheStore != nil {
		_ = s.cacheStore.Delete(ctx, fmt.Sprintf("login:fail:%d", user.ID))
		_ = s.cacheStore.Delete(ctx, fmt.Sprintf("login:fail:%d:lock", user.ID))
	}

	token, err := s.jwt.Generate(user.ID)
	if err != nil {
		return nil, errors.ErrInternal("token generation failed")
	}

	return &pb.LoginResponse{Token: token, UserId: user.ID, Nickname: user.Nickname}, nil
}

func (s *Service) recordLoginFailure(ctx context.Context, userID int64) error {
	if s.cacheStore == nil {
		return nil
	}
	key := fmt.Sprintf("login:fail:%d", userID)
	n, err := s.cacheStore.Incr(ctx, key, 15*time.Minute)
	if err != nil {
		return err
	}
	if n >= 5 && userID > 0 {
		lockKey := fmt.Sprintf("login:fail:%d:lock", userID)
		_ = s.cacheStore.Set(ctx, lockKey, []byte("locked"), 15*time.Minute)
	}
	return nil
}

func (s *Service) GetUser(ctx context.Context, req *pb.GetUserRequest) (*pb.GetUserResponse, error) {
	user, err := s.repo.FindByID(ctx, req.UserId)
	if err != nil {
		if stderrors.Is(err, sql.ErrNoRows) {
			return nil, errors.ErrNotFound("user not found")
		}
		return nil, errors.ErrInternal("database error")
	}

	return s.repo.ToPB(user), nil
}
