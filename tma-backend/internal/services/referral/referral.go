package referral

import (
	"context"
	"errors"
	"fmt"
	"time"

	"tma-backend/internal/domain"
	"tma-backend/pkg/constants"
	"tma-backend/pkg/message"
	"tma-backend/pkg/utils"

	v1Event "fibarium/go-kit/events/v1"
	"fibarium/go-kit/log"
	"fibarium/go-kit/pkg/shutdown"
	v1 "fibarium/notification/pkg/api/notification/v1"

	"github.com/hashicorp/golang-lru/v2/expirable"
	"github.com/puzpuzpuz/xsync/v3"
	"go.uber.org/zap"
)

var timeoutBetweenNotification = 15 * time.Minute

type publisherSvc interface {
	NotificationPersonalMsgSend(ctx context.Context, data *v1.NotificationEvent) error
	NotificationInternalMsgSend(ctx context.Context, data *v1.NotificationEvent) error
	RewardsAchievementsCreateSend(ctx context.Context, data *v1Event.RewardAchievementCreateForUser) error
}

type repo interface {
	GetTelegramUserByReferralID(ctx context.Context, referralID string) (domain.TelegramUser, error)
	CreateReferralTelegramUser(ctx context.Context, invited domain.UserID, items []domain.InvitedByUser) error
	CreateReferralRewards(ctx context.Context, invitedID domain.UserID, items []domain.InvitedByUser) error
	UpdateUserPoints(ctx context.Context, req domain.UpdateUserBalanceRequest) error
}

type userSvc interface {
	GetUserByID(ctx context.Context, id domain.UserID) (domain.TelegramUser, error)
	GetUserByTelegramID(ctx context.Context, id domain.TelegramID) (domain.TelegramUser, error)
	GetCountReferrals(ctx context.Context, userID domain.UserID) uint32
	UpdateUserCacheWithPointsByID(ctx context.Context, id domain.UserID, points domain.Points) error
}

type userReward struct {
	TelegramID   domain.TelegramID
	Amount       float64
	CurrencyType domain.CurrencyType
}

type Service struct {
	shutdown       shutdown.Shutdown
	publisher      publisherSvc
	repo           repo
	userSvc        userSvc
	logger         *log.Logger
	userByReferral *expirable.LRU[string, domain.InvitedByUser]

	usersRewardsCh chan userReward
	usersRewards   *xsync.MapOf[domain.TelegramID, map[domain.CurrencyType]float64] // telegramID -> {TON, 1}, {XTR, 10}, {Points, 100}
	usersLastMsg   *xsync.MapOf[domain.TelegramID, time.Time]

	referralBonus referralBonus
	isInitialized bool
}

func New(
	publisher publisherSvc,
	repo repo,
	userSvc userSvc,
	logger *log.Logger,
) *Service {
	return &Service{
		publisher:      publisher,
		repo:           repo,
		userSvc:        userSvc,
		logger:         logger,
		userByReferral: expirable.NewLRU[string, domain.InvitedByUser](1000, nil, time.Hour),
		usersRewardsCh: make(chan userReward, 100), //nolint:mnd
		usersRewards:   xsync.NewMapOf[domain.TelegramID, map[domain.CurrencyType]float64](),
		usersLastMsg:   xsync.NewMapOf[domain.TelegramID, time.Time](),
	}
}

func (s *Service) Start(ctx context.Context) error {
	s.shutdown = shutdown.New(ctx)

	bonuses, err := getReferralBonus()
	if err != nil {
		return err
	}
	s.referralBonus = bonuses
	s.isInitialized = true

	go s.batchRewardsTransfer()

	return nil
}

func (s *Service) CreateUserInvitedReward(ctx context.Context, user domain.InvitedUser, referralCode string) error {
	if referralCode == "" {
		s.logger.Info("CreateUserInvitedReward: invalid referral code", zap.Any("user", user), zap.String("referralCode", referralCode))
		return nil
	}

	if user.ID == 0 {
		s.logger.Info("CreateUserInvitedReward: invalid user id", zap.Any("user", user))
		return nil
	}

	invitedBy, err := s.getUserByReferralCode(ctx, referralCode)
	if err != nil {
		if errors.Is(err, domain.ErrEntityNotFound) {
			return nil
		}

		return err
	}

	bp := s.referralBonus.CommonBasePoints
	percentages := s.referralBonus.CommonUserInvitePercentages
	if user.IsPremium {
		bp = s.referralBonus.PremiumBasePoints
		percentages = s.referralBonus.PremiumUserInvitePercentages
	}

	var referrals []domain.InvitedByUser
	nextInviterUserID := invitedBy.ID
	for i := 0; i < constants.MaxReferralsDepth; i++ {
		r, err := s.userSvc.GetUserByID(ctx, nextInviterUserID)
		if err != nil {
			if errors.Is(err, domain.ErrEntityNotFound) {
				break
			}

			return err
		}

		referrals = append(referrals, domain.InvitedByUser{
			ID:           r.ID,
			TelegramID:   r.TelegramID,
			UserStatus:   r.Status,
			InviteBonus:  utils.GetValueFromPercentage(uint32(bp), percentages[i]),
			CurrencyType: domain.CurrencyTypePoints,
		})

		if r.InvitedBy == nil {
			break
		}

		nextInviterUserID = *r.InvitedBy
	}

	if len(referrals) == 0 {
		return nil
	}

	err = s.repo.CreateReferralTelegramUser(ctx, user.ID, referrals)
	if err != nil {
		return err
	}

	for level, item := range referrals {
		if item.InviteBonus == 0 {
			continue
		}

		// invite new user message
		err = s.sendNewReferralMessage(ctx, level, item.TelegramID, user.Username, domain.Points(item.InviteBonus))
		if err != nil {
			s.logger.Info("publisherSvc: send new referral invited message failed", zap.Error(err))
		}
	}

	return nil
}

func (s *Service) CreateReferralReward(ctx context.Context, req domain.CreateReferralRewardRequest) error {
	if req.Amount <= 0 {
		s.logger.Info("CreateReferralReward: invalid amount", zap.Any("req", req))
		return nil
	}

	if req.RewardType == domain.RewardTypeUnknown {
		s.logger.Info("CreateReferralReward: invalid reward_type", zap.Any("req", req))
		return nil
	}

	if req.CurrencyType == domain.CurrencyTypeUnknown {
		s.logger.Info("CreateReferralReward: invalid currency_type", zap.Any("req", req))
		return nil
	}

	if req.UserID == 0 && req.TelegramID == 0 {
		s.logger.Info("CreateReferralReward: invalid userID and telegramID", zap.Any("req", req))
		return nil
	}

	userID := req.UserID
	if userID == 0 {
		user, err := s.userSvc.GetUserByID(ctx, userID)
		if err != nil {
			return fmt.Errorf("CreateReferralReward: get user by id failed: %w userID: %d", err, userID)
		}

		userID = user.ID
	}

	referrals, err := s.getUserReferralTree(ctx, userID, req.CurrencyType)
	if err != nil {
		return fmt.Errorf("CreateReferralReward: get referral tree failed: %w userID: %d", err, userID)
	}

	if len(referrals) == 0 {
		return nil
	}

	var params []uint32
	switch req.RewardType {
	case domain.RewardTypeSpinner:
		params = s.referralBonus.SpinnerRewardPercentages
	case domain.RewardTypeShopPayment:
		params = s.referralBonus.ShopPaymentPercentages
	case domain.RewardTypeGuildPayment:
		params = s.referralBonus.GuildPaymentPercentages
	case domain.RewardTypeAchievement:
		params = s.referralBonus.AchievementRewardPercentages
	case domain.RewardTypeTask:
		params = s.referralBonus.TaskRewardPercentages
	case domain.RewardTypeGuildAccess:
		params = s.referralBonus.GuildAccessPercentages
	case domain.RewardTypeGuildGame:
		params = s.referralBonus.GuildGamePercentages
	default:
		s.logger.Info("rewardType not allowed", zap.Any("rewardType", req.RewardType), zap.Any("req", req))
		return nil
	}

	if len(params) < len(referrals) {
		params = params[:len(referrals)]
	}

	for i := range referrals {
		if referrals[i].UserStatus != domain.UserStatusActive {
			continue
		}

		referrals[i].InviteBonus = utils.GetValueFromPercentage(uint32(req.Amount), params[i])
	}

	err = s.repo.CreateReferralRewards(ctx, userID, referrals)
	if err != nil {
		return fmt.Errorf("CreateReferralRewards: create referral rewards %w userID: %d %+v", err, userID, referrals)
	}

	for _, item := range referrals {
		if item.UserStatus != domain.UserStatusActive && item.InviteBonus == 0 {
			continue
		}

		s.usersRewardsCh <- userReward{
			TelegramID:   item.TelegramID,
			Amount:       item.InviteBonus,
			CurrencyType: req.CurrencyType,
		}
	}

	return nil
}

func (s *Service) getUserReferralTree(ctx context.Context, userID domain.UserID, currencyType domain.CurrencyType) ([]domain.InvitedByUser, error) {
	user, err := s.userSvc.GetUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	if user.InvitedBy == nil {
		return nil, nil
	}

	var referrals []domain.InvitedByUser
	nextInviterUserID := *user.InvitedBy
	for i := 0; i < constants.MaxReferralsDepth; i++ {
		r, err := s.userSvc.GetUserByID(ctx, nextInviterUserID)
		if err != nil {
			if errors.Is(err, domain.ErrEntityNotFound) {
				break
			}

			return nil, err
		}

		referrals = append(referrals, domain.InvitedByUser{
			ID:           r.ID,
			TelegramID:   r.TelegramID,
			UserStatus:   r.Status,
			CurrencyType: currencyType,
		})

		if r.InvitedBy == nil {
			break
		}

		nextInviterUserID = *r.InvitedBy
	}

	return referrals, nil
}

func (s *Service) getUserByReferralCode(ctx context.Context, referralCode string) (domain.InvitedByUser, error) {
	item, ok := s.userByReferral.Get(referralCode)
	if ok {
		return item, nil
	}

	user, err := s.repo.GetTelegramUserByReferralID(ctx, referralCode)
	if err != nil {
		return domain.InvitedByUser{}, err
	}

	if user.ID > 0 {
		item = domain.InvitedByUser{
			ID:         user.ID,
			TelegramID: user.TelegramID,
			UserStatus: user.Status,
		}

		if user.InvitedBy != nil {
			item.InvitedByID = *user.InvitedBy
		}

		s.userByReferral.Add(referralCode, item)

		return item, nil
	}

	return domain.InvitedByUser{}, domain.ErrEntityNotFound
}

func (s *Service) sendNewReferralMessage(
	ctx context.Context,
	depth int,
	inviterID domain.TelegramID,
	invitedUsername string,
	points domain.Points,
) error {
	msg := message.NewReferralInvited(invitedUsername, depth, points)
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
		TelegramID: int64(inviterID),
	}

	return s.publisher.NotificationPersonalMsgSend(ctx, userMsg)
}

func (s *Service) sendNewReferralRewardMessage(
	ctx context.Context,
	telegramID domain.TelegramID,
	amount float64,
	currencyType domain.CurrencyType,
) error {
	msg := message.NewReferralReward(amount, currencyType)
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
		TelegramID: int64(telegramID),
	}

	return s.publisher.NotificationPersonalMsgSend(ctx, userMsg)
}

func (s *Service) batchRewardsTransfer() {
	ticker := time.NewTicker(timeoutBetweenNotification)
	defer ticker.Stop()

	for {
		select {
		case <-s.shutdown.Ctx().Done():
			s.flushRewards()
			s.logger.Info("batchRewardsTransfer: successful stopped...")
			return

		case reward := <-s.usersRewardsCh:
			if reward.Amount <= 0 {
				continue
			}

			oldValue, ok := s.usersRewards.Load(reward.TelegramID)
			if ok {
				oldValue[reward.CurrencyType] += reward.Amount
				s.usersRewards.Store(reward.TelegramID, oldValue)
			} else {
				value := make(map[domain.CurrencyType]float64)
				value[reward.CurrencyType] = reward.Amount
				s.usersRewards.Store(reward.TelegramID, value)
			}
		case <-ticker.C:
			s.flushRewards()
		}
	}
}

func (s *Service) flushRewards() {
	currentTime := time.Now().UTC()

	s.usersRewards.Range(func(telegramID domain.TelegramID, value map[domain.CurrencyType]float64) bool {
		lastTime, ok := s.usersLastMsg.Load(telegramID)
		if ok && currentTime.Add(-timeoutBetweenNotification).After(lastTime) {
			return true
		}

		for currencyType, amount := range value {
			err := s.sendNewReferralRewardMessage(s.shutdown.Ctx(), telegramID, amount, currencyType)
			if err != nil {
				s.logger.Info("failed to send new reward message to telegram", zap.Error(err), zap.Any("data", value))
				continue
			}
		}

		s.usersRewards.Delete(telegramID)
		s.usersLastMsg.Store(telegramID, currentTime)

		return true
	})
}

func (s *Service) Close() {
	s.shutdown.Stop()
}
