package video

import (
	"context"

	"mybilibili/pkg/abstraction"
	"mybilibili/pkg/models"
)

type Service struct {
	repo    *Repository
	storage *abstraction.MinioStorageService
}

func NewService(repo *Repository, storage *abstraction.MinioStorageService) *Service {
	return &Service{repo: repo, storage: storage}
}

func (s *Service) GetVideo(ctx context.Context, id int64) (*Video, error) {
	return s.repo.GetVideoByID(ctx, id)
}

// GetVideoByBVID 按对外 bvid（BV 号）查询视频。
func (s *Service) GetVideoByBVID(ctx context.Context, bvid string) (*Video, error) {
	return s.repo.GetVideoByBVID(ctx, bvid)
}

func (s *Service) ListByManuscript(ctx context.Context, manuscriptID int64) ([]*Video, error) {
	return s.repo.ListByManuscript(ctx, manuscriptID)
}

func (s *Service) ListCategories(ctx context.Context) ([]*models.Category, error) {
	return s.repo.ListCategories(ctx)
}

func (s *Service) CreateCategory(ctx context.Context, name string, parentID int64, sortOrder int32) error {
	_, err := s.repo.CreateCategory(ctx, name, parentID, sortOrder)
	return err
}

func (s *Service) UpdateCategory(ctx context.Context, id int64, name string, parentID int64, sortOrder int32) error {
	return s.repo.UpdateCategory(ctx, id, name, parentID, sortOrder)
}

func (s *Service) DeleteCategory(ctx context.Context, id int64) error {
	return s.repo.DeleteCategory(ctx, id)
}

func (s *Service) ListBanners(ctx context.Context, bannerType int32) ([]*BannerImage, error) {
	return s.repo.ListBanners(ctx, bannerType)
}

func (s *Service) ListBannersByCategory(ctx context.Context, bannerType int32, categoryID int64) ([]*BannerImage, error) {
	return s.repo.ListBannersByCategory(ctx, bannerType, categoryID)
}

func (s *Service) ListBannersHistory(ctx context.Context, bannerType int32, categoryID int64) ([]*BannerImage, error) {
	return s.repo.ListBannersHistory(ctx, bannerType, categoryID)
}

func (s *Service) CreateBanner(ctx context.Context, b *BannerImage) error {
	_, err := s.repo.CreateBanner(ctx, b)
	return err
}

func (s *Service) UpdateBanner(ctx context.Context, id int64, b *BannerImage) error {
	return s.repo.UpdateBanner(ctx, id, b)
}

func (s *Service) DeleteBanner(ctx context.Context, id int64) error {
	return s.repo.DeleteBanner(ctx, id)
}

func (s *Service) Statistics(ctx context.Context) (map[string]interface{}, error) {
	return s.repo.GetStatistics(ctx)
}

func (s *Service) ListUserManuscriptIDs(ctx context.Context, userID int64) ([]int64, error) {
	return s.repo.ListUserManuscriptIDs(ctx, userID)
}

func (s *Service) ListUserVideoIDs(ctx context.Context, userID int64) ([]int64, error) {
	return s.repo.ListUserVideoIDs(ctx, userID)
}

func (s *Service) BatchDeleteVideos(ctx context.Context, ids []int64) error {
	return s.repo.BatchDeleteVideos(ctx, ids)
}
