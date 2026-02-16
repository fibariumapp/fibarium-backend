package rewards

import (
	"context"
	"errors"
	"fmt"
	"time"

	"tma-backend/internal/domain"
	"tma-backend/pkg/config"
	"tma-backend/pkg/message"
	"tma-backend/pkg/utils"

	v1Event "fibarium/go-kit/events/v1"
	v1 "fibarium/notification/pkg/api/notification/v1"

	"github.com/hashicorp/golang-lru/v2/expirable"
	"fibarium/go-kit/log"
	"go.uber.org/zap"
)

type AchievementCreateForUser struct {
	UserID          domain.UserID
	AchievementType domain.AchievementType
}

type publisherSvc interface {
	NotificationPersonalMsgSend(ctx context.Context, data *v1.NotificationEvent) error
	NotificationInternalMsgSend(ctx context.Context, data *v1.NotificationEvent) error
	RewardsAchievementsCreateSend(ctx context.Context, data *v1Event.RewardAchievementCreateForUser) error
	ReferralsRewardCreateSend(_ context.Context, data *v1Event.RewardForReferral) error
}

type repo interface {
	UpdateUserPoints(ctx context.Context, req domain.UpdateUserBalanceRequest) error
	GetAchievementByType(ctx context.Context, achType domain.AchievementType) (domain.Achievement, error)
	CreateAchievementForUser(ctx context.Context, achievementID domain.AchievementID, userID domain.UserID, points domain.Points) error
	CheckUserAchievementStatus(ctx context.Context, userID domain.UserID, achID domain.AchievementID) (domain.UserAchievementStatus, error)
}

type userSvc interface {
	GetUserByTelegramID(ctx context.Context, id domain.TelegramID) (domain.TelegramUser, error)
	GetCountReferrals(ctx context.Context, userID domain.UserID) uint32
	UpdateUserCacheWithPointsByID(ctx context.Context, id domain.UserID, points domain.Points) error
	GetUserByID(ctx context.Context, id domain.UserID) (domain.TelegramUser, error)
}

type Service struct {
	publisherSvc         publisherSvc
	repo                 repo
	userSvc              userSvc
	logger               *log.Logger
	achievements         *expirable.LRU[domain.AchievementType, domain.Achievement]
	userAchievementExist *expirable.LRU[string, struct{}]
	staticFile           config.StaticFile
}

func New(
	publisherSvc publisherSvc,
	repo repo,
	userSvc userSvc,
	staticFile config.StaticFile,
	logger *log.Logger,
) *Service {
	return &Service{
		publisherSvc:         publisherSvc,
		repo:                 repo,
		userSvc:              userSvc,
		logger:               logger,
		staticFile:           staticFile,
		achievements:         expirable.NewLRU[domain.AchievementType, domain.Achievement](10, nil, time.Hour), //nolint:mnd
		userAchievementExist: expirable.NewLRU[string, struct{}](10000, nil, 24*time.Hour),                     //nolint:mnd
	}
}

func (s *Service) CreateAchievement(ctx context.Context, req AchievementCreateForUser) error {
	user, err := s.userSvc.GetUserByID(ctx, req.UserID)
	if err != nil {
		if errors.Is(err, domain.ErrEntityNotFound) {
			s.logger.Info("CreateAchievement UserNotFound", zap.Error(err), zap.Uint64("userID", uint64(req.UserID)))
			return nil
		}

		return err
	}

	ach, err := s.GetAchievementByType(ctx, req.AchievementType)
	if err != nil {
		if errors.Is(err, domain.ErrEntityNotFound) {
			s.logger.Info("CreateAchievement GetAchievementByType not found", zap.Uint32("achType", uint32(req.AchievementType)), zap.Error(err))
			return nil
		}

		return err
	}

	exist, err := s.GetUserAchievementStatus(ctx, user.ID, req.AchievementType)
	if err != nil {
		s.logger.Info("UserAchievementExist err", zap.Error(err))
	}

	if exist {
		return nil
	}

	bonusPoints := ach.Points
	if user.UserPrivilege != nil && user.UserPrivilege.PointerBoost > 0 {
		bonusPoints += domain.Points(utils.GetValueFromPercentage(uint32(bonusPoints), user.UserPrivilege.PointerBoost))
	}

	err = s.repo.CreateAchievementForUser(ctx, ach.ID, user.ID, bonusPoints)
	if err != nil {
		return err
	}
	key := fmt.Sprintf("%d_%d", user.ID, ach.AchievementType)
	s.userAchievementExist.Add(key, struct{}{})

	if user.InvitedBy != nil {
		err = s.publisherSvc.ReferralsRewardCreateSend(ctx, &v1Event.RewardForReferral{
			Identifier:   &v1Event.RewardForReferral_UserID{UserID: int64(req.UserID)},
			RewardType:   uint32(domain.RewardTypeAchievement),
			Earned:       float64(ach.Points),
			CurrencyType: uint32(domain.CurrencyTypePoints),
		})
		if err != nil {
			s.logger.Error("CreateAchievement ReferralsRewardCreateSend publisherSvc", zap.Error(err))
		}
	}

	var bannerURL string
	if ach.BannerURL != nil {
		bannerURL = "https://static.fibarium.com/badges/" + *ach.BannerURL
	}
	msg := message.AchievementUnlocked(ach.Name, bonusPoints)
	userMsg := &v1.NotificationEvent{
		Text:      msg.TextEn,
		Service:   v1.ExternalService_Telegram,
		Type:      v1.MessageType_PersonalMessage,
		ParseMode: v1.ParseMode_Markdown,
		TgPayload: &v1.TgPayload{
			DisableNotification:   false,
			DisableWebPagePreview: true,
		},
		CreatedAt:  time.Now().UTC().Unix(),
		TelegramID: int64(user.TelegramID),
	}
	if bannerURL != "" {
		userMsg.BackgroundImage = &bannerURL
	}
	err = s.publisherSvc.NotificationPersonalMsgSend(ctx, userMsg)
	if err != nil {
		return err
	}

	return nil
}

func (s *Service) GetUserAchievementStatus(ctx context.Context, userID domain.UserID, achType domain.AchievementType) (bool, error) {
	key := fmt.Sprintf("%d_%d", userID, achType)

	_, ok := s.userAchievementExist.Get(key)
	if ok {
		return true, nil
	}

	ach, err := s.GetAchievementByType(ctx, achType)
	if err != nil {
		return false, err
	}

	result, err := s.repo.CheckUserAchievementStatus(ctx, userID, ach.ID)
	if err != nil {
		return false, err
	}

	if result.Exist {
		s.userAchievementExist.Add(key, struct{}{})
	}

	return result.Exist, nil
}

func (s *Service) GetAchievementByType(ctx context.Context, achType domain.AchievementType) (domain.Achievement, error) {
	item, ok := s.achievements.Get(achType)
	if ok {
		return item, nil
	}

	var err error
	item, err = s.repo.GetAchievementByType(ctx, achType)
	if err != nil {
		return domain.Achievement{}, err
	}

	if item.ID == 0 || item.IsActive == false {
		return domain.Achievement{}, domain.ErrEntityNotFound
	}

	s.achievements.Add(achType, item)

	return item, nil
}
