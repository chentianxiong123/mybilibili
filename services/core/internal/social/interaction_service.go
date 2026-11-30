package social

import (
	"context"
	"database/sql"

	"mybilibili/core/internal/events"
	"mybilibili/pkg/errors"
	pb "mybilibili/pkg/pb"
	"mybilibili/pkg/repository"
)

type EventPublisher = events.EventPublisher

type Notifier interface {
	SendMessage(ctx context.Context, senderID, receiverID int64, content string, msgType int32)
	SendNotification(ctx context.Context, senderID, receiverID int64, content string, msgType int32, targetID, commentID int64)
}

type ProfileRecorder interface {
	RecordWatch(ctx context.Context, userID, categoryID int64, tags []string, duration int64) error
	RecordLike(ctx context.Context, userID, categoryID int64, tags []string) error
	RecordCollect(ctx context.Context, userID, categoryID int64, tags []string) error
}

type InteractionService struct {
	pb.UnimplementedInteractionServiceServer
	repo            *InteractionRepository
	publisher       *EventPublisher
	db              *sql.DB
	notifier        Notifier
	profileRecorder ProfileRecorder
	followSvc       *FollowService
}

func NewInteractionService(repo *InteractionRepository) *InteractionService {
	return &InteractionService{repo: repo}
}

func (s *InteractionService) SetFollowService(fs *FollowService) {
	s.followSvc = fs
}

func (s *InteractionService) Repo() *InteractionRepository {
	return s.repo
}

func (s *InteractionService) SetDB(db *sql.DB) {
	s.db = db
}

func (s *InteractionService) SetNotifier(n Notifier) {
	s.notifier = n
}

func (s *InteractionService) SetProfileRecorder(pr ProfileRecorder) {
	s.profileRecorder = pr
	// 同一份 recorder 供 HTTP 观看上报路径（SocialHandler）复用。
	setWatchRecorder(pr)
}

func (s *InteractionService) SetEventPublisher(p *EventPublisher) {
	s.publisher = p
}

func (s *InteractionService) LikeManuscript(ctx context.Context, req *pb.LikeManuscriptRequest) (*pb.LikeManuscriptResponse, error) {
	liked, _ := s.repo.HasInteraction(ctx, req.UserId, "MANUSCRIPT", "LIKE", req.ManuscriptId)
	if !liked {
		_ = s.repo.AddInteraction(ctx, req.UserId, "MANUSCRIPT", "LIKE", req.ManuscriptId)
		_ = s.repo.IncrementManuscriptCount(ctx, "like_count", req.ManuscriptId)
		_ = repository.UpsertDailyMetric(ctx, s.db, req.ManuscriptId, req.UserId, "like_count", 1)
		s.publishAnalytics(ctx, req.ManuscriptId, req.UserId, "MANUSCRIPT_LIKE", "like_count", 1)
		s.sendLikeNotification(ctx, req.UserId, req.ManuscriptId)
		if s.profileRecorder != nil && s.db != nil {
			catID, tags := manuscriptProfileHints(ctx, s.db, req.ManuscriptId)
			_ = s.profileRecorder.RecordLike(ctx, req.UserId, catID, tags)
		}
	}
	count, _ := s.repo.GetManuscriptCount(ctx, "like_count", req.ManuscriptId)
	return &pb.LikeManuscriptResponse{Liked: true, LikeCount: count}, nil
}

func (s *InteractionService) UnlikeManuscript(ctx context.Context, req *pb.UnlikeManuscriptRequest) (*pb.UnlikeManuscriptResponse, error) {
	// 未点赞的用户取消点赞是幂等操作：不能无条件 -1，否则反复调用会把
	// like_count 扣成 0（种子数据本来就跟互动行数不一致，会越扣越歪）。
	liked, _ := s.repo.HasInteraction(ctx, req.UserId, "MANUSCRIPT", "LIKE", req.ManuscriptId)
	if liked {
		_ = s.repo.RemoveInteraction(ctx, req.UserId, "MANUSCRIPT", "LIKE", req.ManuscriptId)
		_ = s.repo.DecrementManuscriptCount(ctx, "like_count", req.ManuscriptId)
		_ = repository.UpsertDailyMetric(ctx, s.db, req.ManuscriptId, req.UserId, "like_count", -1)
		s.publishAnalytics(ctx, req.ManuscriptId, req.UserId, "MANUSCRIPT_UNLIKE", "like_count", -1)
	}
	count, _ := s.repo.GetManuscriptCount(ctx, "like_count", req.ManuscriptId)
	return &pb.UnlikeManuscriptResponse{Liked: false, LikeCount: count}, nil
}

func (s *InteractionService) CoinManuscript(ctx context.Context, req *pb.CoinManuscriptRequest) (*pb.CoinManuscriptResponse, error) {
	// FINDING-063 修复：尊重 req.CoinCount（此前恒扣 1 币）。
	coins := req.CoinCount
	if coins <= 0 {
		coins = 1
	}
	// 原子投币：余额扣减 + 互动记录 + 稿件计数在同一事务内完成，
	// 且按 req.CoinCount 真实扣 N 币（此前只扣 1 币却校验 N 币）。
	if _, err := s.repo.CoinManuscriptAtomic(ctx, req.UserId, req.ManuscriptId, int(coins)); err != nil {
		return nil, errors.ErrResourceExhausted("insufficient coins")
	}
	// 以下为事务外的副作用（指标/分析），失败不影响资金正确性。
	_ = repository.UpsertDailyMetric(ctx, s.db, req.ManuscriptId, req.UserId, "coin_count", coins)
	s.publishAnalytics(ctx, req.ManuscriptId, req.UserId, "MANUSCRIPT_COIN", "coin_count", int64(coins))
	return &pb.CoinManuscriptResponse{Success: true}, nil
}

func (s *InteractionService) CollectManuscript(ctx context.Context, req *pb.CollectManuscriptRequest) (*pb.CollectManuscriptResponse, error) {
	collected, _ := s.repo.HasInteraction(ctx, req.UserId, "MANUSCRIPT", "COLLECT", req.ManuscriptId)
	if !collected {
		_ = s.repo.AddInteraction(ctx, req.UserId, "MANUSCRIPT", "COLLECT", req.ManuscriptId)
		_ = s.repo.IncrementManuscriptCount(ctx, "collect_count", req.ManuscriptId)
		_ = repository.UpsertDailyMetric(ctx, s.db, req.ManuscriptId, req.UserId, "collect_count", 1)
		s.publishAnalytics(ctx, req.ManuscriptId, req.UserId, "MANUSCRIPT_COLLECT", "collect_count", 1)
		if s.profileRecorder != nil && s.db != nil {
			catID, tags := manuscriptProfileHints(ctx, s.db, req.ManuscriptId)
			_ = s.profileRecorder.RecordCollect(ctx, req.UserId, catID, tags)
		}
	}
	return &pb.CollectManuscriptResponse{Collected: true}, nil
}

func (s *InteractionService) UncollectManuscript(ctx context.Context, req *pb.UncollectManuscriptRequest) (*pb.UncollectManuscriptResponse, error) {
	_ = s.repo.RemoveInteraction(ctx, req.UserId, "MANUSCRIPT", "COLLECT", req.ManuscriptId)
	_ = s.repo.DecrementManuscriptCount(ctx, "collect_count", req.ManuscriptId)
	_ = repository.UpsertDailyMetric(ctx, s.db, req.ManuscriptId, req.UserId, "collect_count", -1)
	s.publishAnalytics(ctx, req.ManuscriptId, req.UserId, "MANUSCRIPT_UNCOLLECT", "collect_count", -1)
	return &pb.UncollectManuscriptResponse{Collected: false}, nil
}

func (s *InteractionService) ShareManuscript(ctx context.Context, req *pb.ShareManuscriptRequest) (*pb.ShareManuscriptResponse, error) {
	_ = s.repo.AddInteraction(ctx, req.UserId, "MANUSCRIPT", "SHARE", req.ManuscriptId)
	_ = s.repo.IncrementManuscriptCount(ctx, "share_count", req.ManuscriptId)
	_ = repository.UpsertDailyMetric(ctx, s.db, req.ManuscriptId, req.UserId, "share_count", 1)
	s.publishAnalytics(ctx, req.ManuscriptId, req.UserId, "MANUSCRIPT_SHARE", "share_count", 1)
	return &pb.ShareManuscriptResponse{Success: true}, nil
}

func (s *InteractionService) GetInteractionStatus(ctx context.Context, req *pb.GetInteractionStatusRequest) (*pb.GetInteractionStatusResponse, error) {
	liked, _ := s.repo.HasInteraction(ctx, req.UserId, "MANUSCRIPT", "LIKE", req.ManuscriptId)
	collected, _ := s.repo.HasInteraction(ctx, req.UserId, "MANUSCRIPT", "COLLECT", req.ManuscriptId)
	shared, _ := s.repo.HasInteraction(ctx, req.UserId, "MANUSCRIPT", "SHARE", req.ManuscriptId)
	coinCount, _ := s.repo.CountInteraction(ctx, "MANUSCRIPT", "COIN", req.ManuscriptId)
	return &pb.GetInteractionStatusResponse{
		Liked: liked, Collected: collected, Shared: shared, CoinCount: coinCount,
	}, nil
}

func (s *InteractionService) FollowUser(ctx context.Context, req *pb.FollowUserRequest) (*pb.FollowUserResponse, error) {
	if s.followSvc == nil {
		// 没有可用的关注服务时不能伪造 Following=true：零副作用却报成功
		// 会让调用方误以为关注已落库。明确返回错误，由上层决定降级展示。
		return nil, errors.ErrInternal("follow service unavailable")
	}
	if err := s.followSvc.Follow(ctx, req.UserId, req.TargetUserId); err != nil {
		return nil, err
	}
	return &pb.FollowUserResponse{Following: true}, nil
}

func (s *InteractionService) UnfollowUser(ctx context.Context, req *pb.UnfollowUserRequest) (*pb.UnfollowUserResponse, error) {
	if s.followSvc != nil {
		_ = s.followSvc.Unfollow(ctx, req.UserId, req.TargetUserId)
	}
	return &pb.UnfollowUserResponse{Following: false}, nil
}

func (s *InteractionService) CheckFollow(ctx context.Context, req *pb.CheckFollowRequest) (*pb.CheckFollowResponse, error) {
	following := false
	if s.followSvc != nil {
		following, _ = s.followSvc.IsFollowing(ctx, req.UserId, req.TargetUserId)
	}
	return &pb.CheckFollowResponse{Following: following}, nil
}

// clampCount32 把计数钳制到 int32 范围，避免溢出（gosec G115）。
func clampCount32(v int64) int32 {
	if v > 2147483647 {
		return 2147483647
	}
	if v < -2147483648 {
		return -2147483648
	}
	return int32(v)
}

func (s *InteractionService) GetFollowCount(ctx context.Context, req *pb.GetFollowCountRequest) (*pb.GetFollowCountResponse, error) {
	var following, followers int32
	if s.followSvc != nil {
		f, _ := s.followSvc.FollowingCount(ctx, req.UserId)
		fol, _ := s.followSvc.FollowerCount(ctx, req.UserId)
		following = clampCount32(f)
		followers = clampCount32(fol)
	}
	return &pb.GetFollowCountResponse{FollowingCount: following, FollowerCount: followers}, nil
}

func (s *InteractionService) GetLikedManuscripts(ctx context.Context, req *pb.GetLikedManuscriptsRequest) (*pb.GetLikedManuscriptsResponse, error) {
	ids, _ := s.repo.GetInteractionIDs(ctx, req.UserId, "MANUSCRIPT", "LIKE")
	return &pb.GetLikedManuscriptsResponse{ManuscriptIds: ids}, nil
}

func (s *InteractionService) GetCollectedManuscripts(ctx context.Context, req *pb.GetCollectedManuscriptsRequest) (*pb.GetCollectedManuscriptsResponse, error) {
	ids, _ := s.repo.GetInteractionIDs(ctx, req.UserId, "MANUSCRIPT", "COLLECT")
	return &pb.GetCollectedManuscriptsResponse{ManuscriptIds: ids}, nil
}

func (s *InteractionService) AddWatchHistory(ctx context.Context, req *pb.AddWatchHistoryRequest) (*pb.AddWatchHistoryResponse, error) {
	_ = s.repo.UpsertWatchHistory(ctx, req.UserId, req.ManuscriptId, req.ProgressSeconds)
	// 观看行为是画像最主要的来源：在 social 层（而非 manuscript 包的 view_count+1
	// 路径）记录，避免与稿件服务的并发改动冲突。进度秒数作为观看时长上报。
	if s.profileRecorder != nil && s.db != nil {
		catID, tags := manuscriptProfileHints(ctx, s.db, req.ManuscriptId)
		_ = s.profileRecorder.RecordWatch(ctx, req.UserId, catID, tags, int64(req.ProgressSeconds))
	}
	return &pb.AddWatchHistoryResponse{}, nil
}

func (s *InteractionService) GetWatchHistory(ctx context.Context, req *pb.GetWatchHistoryRequest) (*pb.GetWatchHistoryResponse, error) {
	items, _ := s.repo.GetWatchHistory(ctx, req.UserId, req.Page, req.PageSize)
	return &pb.GetWatchHistoryResponse{Items: items}, nil
}

func (s *InteractionService) ClearWatchHistory(ctx context.Context, req *pb.ClearWatchHistoryRequest) (*pb.ClearWatchHistoryResponse, error) {
	_ = s.repo.ClearWatchHistory(ctx, req.UserId)
	return &pb.ClearWatchHistoryResponse{}, nil
}

func (s *InteractionService) publishAnalytics(ctx context.Context, manuscriptID, userID int64, eventType, metricType string, delta int64) {
	if s.publisher != nil {
		_ = s.publisher.PublishAnalytics(ctx, manuscriptID, userID, eventType, metricType, delta)
	}
}

func (s *InteractionService) sendLikeNotification(ctx context.Context, senderID, manuscriptID int64) {
	if s.db == nil || s.notifier == nil {
		return
	}
	var ownerID int64
	var title string
	err := s.db.QueryRowContext(ctx,
		`SELECT user_id, COALESCE(title,'') FROM manuscripts WHERE id = $1`, manuscriptID).Scan(&ownerID, &title)
	if err != nil || ownerID == 0 || ownerID == senderID {
		return
	}
	s.notifier.SendNotification(ctx, senderID, ownerID, "赞了你的视频《"+title+"》", 4, manuscriptID, 0)
}
