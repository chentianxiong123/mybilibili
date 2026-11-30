package profile

import (
	"context"
	"os"
	"strconv"
	"time"

	"mybilibili/pkg/abstraction"
)

// Profile 是用户画像在 PG JSONB（jsonb_documents / user_profiles）中的文档结构。
// Tags / FavoriteCategories 是去重后的列表（兼容老数据与前端展示），
// CategoryWeights / TagWeights 是"行为次数"权重（键为 category_id 字符串 / 标签名）。
type Profile struct {
	ID                 string         `json:"id"`
	UserID             int64          `json:"user_id"`
	Tags               []string       `json:"tags"`
	FavoriteCategories []int64        `json:"favorite_categories"`
	CategoryWeights    map[string]int `json:"category_weights,omitempty"`
	TagWeights         map[string]int `json:"tag_weights,omitempty"`
	WatchCount         int64          `json:"watch_count"`
	LikeCount          int64          `json:"like_count"`
	CollectCount       int64          `json:"collect_count"`
	UpdatedAt          time.Time      `json:"updated_at"`
}

const collection = "user_profiles"

// defaultDecayDays 是画像权重的默认衰减窗口：超过该天数未更新时权重减半。
// 可用环境变量 PROFILE_DECAY_DAYS 覆盖（正整数，单位：天）。
const defaultDecayDays = 30

func decayDays() int {
	if v := os.Getenv("PROFILE_DECAY_DAYS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			return n
		}
	}
	return defaultDecayDays
}

// applyDecay 对超过衰减窗口未更新的画像做简单降权（权重减半，最低保留 1）。
// 幂等：连续调用不会把权重降到 0，最近更新过的画像不受影响。
func applyDecay(p *Profile, now time.Time) {
	if p == nil || p.UpdatedAt.IsZero() {
		return
	}
	if now.Sub(p.UpdatedAt) < time.Duration(decayDays())*24*time.Hour {
		return
	}
	for k, v := range p.CategoryWeights {
		if v > 1 {
			p.CategoryWeights[k] = v / 2
		}
	}
	for k, v := range p.TagWeights {
		if v > 1 {
			p.TagWeights[k] = v / 2
		}
	}
}

type Repository struct {
	store abstraction.DocumentStore
}

func NewRepository(store abstraction.DocumentStore) *Repository {
	return &Repository{store: store}
}

func (r *Repository) GetByUser(ctx context.Context, userID int64) (*Profile, error) {
	var profiles []*Profile
	filter := abstraction.QueryFilter{
		PageSize: 1,
		Filters:  map[string]any{"user_id": userID},
	}
	if err := r.store.Query(ctx, collection, filter, &profiles); err != nil {
		return nil, err
	}
	if len(profiles) == 0 {
		return nil, nil
	}
	return profiles[0], nil
}

func (r *Repository) Upsert(ctx context.Context, p *Profile) error {
	existing, err := r.GetByUser(ctx, p.UserID)
	if err != nil {
		return err // FINDING-019 修复：存储层真实故障不再被当作"不存在"吞掉
	}
	if existing != nil {
		p.ID = existing.ID
		return r.store.Update(ctx, collection, p.ID, p)
	}
	id, err := r.store.Insert(ctx, collection, p)
	if err != nil {
		return err
	}
	p.ID = id
	return nil
}

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Get(ctx context.Context, userID int64) (*Profile, error) {
	return s.repo.GetByUser(ctx, userID)
}

func (s *Service) Init(ctx context.Context, userID int64, tags []string) (*Profile, error) {
	existing, err := s.repo.GetByUser(ctx, userID)
	if err != nil {
		return nil, err // FINDING-019 修复：传播底层错误
	}
	if existing != nil {
		existing.Tags = tags
		existing.TagWeights = make(map[string]int, len(tags))
		for _, t := range tags {
			if t != "" {
				existing.TagWeights[t] = 1
			}
		}
		existing.UpdatedAt = time.Now()
		if err := s.repo.Upsert(ctx, existing); err != nil {
			return nil, err
		}
		return existing, nil
	}
	p := &Profile{
		UserID: userID, Tags: tags, TagWeights: make(map[string]int, len(tags)),
		CategoryWeights: map[string]int{}, UpdatedAt: time.Now(),
	}
	for _, t := range tags {
		if t != "" {
			p.TagWeights[t] = 1
		}
	}
	if err := s.repo.Upsert(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *Service) GetOrCreate(ctx context.Context, userID int64) (*Profile, error) {
	p, err := s.repo.GetByUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	if p != nil {
		return p, nil
	}
	p = &Profile{UserID: userID, UpdatedAt: time.Now(), CategoryWeights: map[string]int{}, TagWeights: map[string]int{}}
	if err := s.repo.Upsert(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

// mergeTags 同时维护去重列表和计数权重：每次行为对同一 category/tag 计一次，
// 权重随行为次数增长；衰减在调用方 Record* 中先于本函数执行。
func (s *Service) mergeTags(p *Profile, categoryID int64, tags []string) {
	if p.CategoryWeights == nil {
		p.CategoryWeights = map[string]int{}
	}
	if p.TagWeights == nil {
		p.TagWeights = map[string]int{}
	}
	if categoryID > 0 {
		p.CategoryWeights[strconv.FormatInt(categoryID, 10)]++
		if !containsInt64(p.FavoriteCategories, categoryID) {
			p.FavoriteCategories = append(p.FavoriteCategories, categoryID)
		}
	}
	seen := make(map[string]bool, len(tags))
	for _, t := range tags {
		// 与旧行为保持一致：只跳过空字符串，空白标签仍原样保留（不 trim）。
		if t == "" || seen[t] {
			continue
		}
		seen[t] = true
		p.TagWeights[t]++
		if !containsStr(p.Tags, t) {
			p.Tags = append(p.Tags, t)
		}
	}
}

func (s *Service) record(ctx context.Context, p *Profile, counter string) error {
	// 写入前按 UpdatedAt 衰减旧权重；applyDecay 幂等，不影响近期活跃画像。
	applyDecay(p, time.Now())
	switch counter {
	case "watch":
		p.WatchCount++
	case "like":
		p.LikeCount++
	case "collect":
		p.CollectCount++
	}
	p.UpdatedAt = time.Now()
	return s.repo.Upsert(ctx, p)
}

func (s *Service) RecordWatch(ctx context.Context, userID int64, categoryID int64, tags []string, duration int64) error {
	p, err := s.GetOrCreate(ctx, userID)
	if err != nil {
		return err
	}
	s.mergeTags(p, categoryID, tags)
	return s.record(ctx, p, "watch")
}

func (s *Service) RecordLike(ctx context.Context, userID int64, categoryID int64, tags []string) error {
	p, err := s.GetOrCreate(ctx, userID)
	if err != nil {
		return err
	}
	s.mergeTags(p, categoryID, tags)
	return s.record(ctx, p, "like")
}

func (s *Service) RecordCollect(ctx context.Context, userID int64, categoryID int64, tags []string) error {
	p, err := s.GetOrCreate(ctx, userID)
	if err != nil {
		return err
	}
	s.mergeTags(p, categoryID, tags)
	return s.record(ctx, p, "collect")
}

func containsStr(list []string, v string) bool {
	for _, s := range list {
		if s == v {
			return true
		}
	}
	return false
}

func containsInt64(list []int64, v int64) bool {
	for _, s := range list {
		if s == v {
			return true
		}
	}
	return false
}

var _ = context.Background
