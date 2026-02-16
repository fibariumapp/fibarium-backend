package user

import (
	"context"
	"time"

	"tma-backend/internal/domain"

	"github.com/hashicorp/golang-lru/v2/expirable"
	"github.com/puzpuzpuz/xsync/v3"
)

type repo interface {
	GetTelegramUserByID(ctx context.Context, tgUserID domain.UserID) (domain.TelegramUser, error)
	GetTelegramUserByTelegramID(ctx context.Context, telegramID domain.TelegramID) (domain.TelegramUser, error)
	GetCountReferrals(ctx context.Context, userID domain.UserID) (uint32, error)
}

type repoIndexer interface {
	GetUserTonWallet(ctx context.Context, userID domain.UserID) (string, error)
}

type Service struct {
	repo                   repo
	repoIndexer            repoIndexer
	userCache              *expirable.LRU[domain.UserID, domain.TelegramUser]
	mappingID              *xsync.MapOf[domain.TelegramID, domain.UserID]
	userReferralCountCache *expirable.LRU[domain.UserID, uint32]
}

func New(repo repo, repoIndexer repoIndexer) *Service {
	return &Service{
		repo:                   repo,
		repoIndexer:            repoIndexer,
		userCache:              expirable.NewLRU[domain.UserID, domain.TelegramUser](10000, nil, 10*time.Minute),
		mappingID:              xsync.NewMapOf[domain.TelegramID, domain.UserID](),
		userReferralCountCache: expirable.NewLRU[domain.UserID, uint32](10000, nil, time.Hour), //nolint:mnd
	}
}

func (s *Service) GetUserByTelegramID(ctx context.Context, id domain.TelegramID) (domain.TelegramUser, error) {
	userID, ok := s.mappingID.Load(id)
	if ok {
		return s.GetUserByID(ctx, userID)
	}

	user, err := s.repo.GetTelegramUserByTelegramID(ctx, id)
	if err != nil {
		return user, err
	}

	s.mappingID.Store(id, user.ID)

	return s.GetUserByID(ctx, user.ID)
}

func (s *Service) GetUserByID(ctx context.Context, id domain.UserID) (domain.TelegramUser, error) {
	user, ok := s.userCache.Get(id)
	if ok {
		return user, nil
	}

	var err error
	user, err = s.repo.GetTelegramUserByID(ctx, id)
	if err != nil {
		return user, err
	}

	if user.ID == 0 {
		return user, domain.ErrEntityNotFound
	}

	tonWallet, _ := s.repoIndexer.GetUserTonWallet(ctx, user.ID)
	if tonWallet != "" {
		user.TonWallet = &tonWallet
	}

	s.userCache.Add(id, user)

	return user, nil
}

func (s *Service) UpdateUserCacheWithPointsByID(ctx context.Context, id domain.UserID, points domain.Points) error {
	user, err := s.GetUserByID(ctx, id)
	if err != nil {
		return err
	}

	user.BalancePoints += points
	user.TotalPoints += points
	s.userCache.Add(id, user)

	return nil
}

// UpdateUserCacheWithTonWallet update user cache after bind ton wallet for future tasks
func (s *Service) UpdateUserCacheWithTonWallet(ctx context.Context, id domain.UserID, wallet string) error {
	user, err := s.GetUserByID(ctx, id)
	if err != nil {
		return err
	}

	user.TonWallet = &wallet
	s.userCache.Add(id, user)

	return nil
}

func (s *Service) GetCountReferrals(ctx context.Context, userID domain.UserID) uint32 {
	if count, ok := s.userReferralCountCache.Get(userID); ok {
		return count
	}

	count, _ := s.repo.GetCountReferrals(ctx, userID)
	s.userReferralCountCache.Add(userID, count)

	return count
}

func (s *Service) InvalidateCache(_ context.Context, id domain.UserID) {
	s.userCache.Remove(id)
}
