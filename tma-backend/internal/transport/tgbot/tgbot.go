package tgbot

import (
	"context"
	"errors"
	"net/http"
	"time"

	"tma-backend/internal/app/tgbot/config"
	"tma-backend/internal/domain"
	"tma-backend/internal/usecase/payments"
	"tma-backend/pkg/generate"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"github.com/google/uuid"
	"fibarium/go-kit/constants"
	v1Event "fibarium/go-kit/events/v1"
	"fibarium/go-kit/log"
	"fibarium/go-kit/utils"
	v1 "fibarium/notification/pkg/api/notification/v1"

	"go.uber.org/zap"
)

type repo interface {
	CreateTelegramUser(ctx context.Context, req domain.CreateTelegramUserRequest) (domain.UserID, error)

	GetTelegramUserByID(ctx context.Context, userID domain.UserID) (domain.TelegramUser, error)
	GetTelegramUserByTelegramID(ctx context.Context, telegramID domain.TelegramID) (domain.TelegramUser, error)
}

type publisherSvc interface {
	NotificationPersonalMsgSend(ctx context.Context, data *v1.NotificationEvent) error
	UsersProfileUpdateSend(_ context.Context, data *v1Event.UserProfileUpdateEvent) error
	ReferralsInvitedCreateSend(_ context.Context, data *v1Event.ReferralUserInvited) error
}

type userSvc interface {
	GetUserByTelegramID(ctx context.Context, id domain.TelegramID) (domain.TelegramUser, error)
}

type Service struct {
	repo         repo
	userSvc      userSvc
	publisherSvc publisherSvc
	logger       *log.Logger
	botSvc       *bot.Bot
	paymentSvc   *payments.Service
	cfg          *config.Config
	isStarted    bool
}

func New(
	cfg *config.Config,
	repo repo,
	userSvc userSvc,
	paymentSvc *payments.Service,
	publisherSvc publisherSvc,
	logger *log.Logger,
) *Service {
	return &Service{
		repo:         repo,
		userSvc:      userSvc,
		paymentSvc:   paymentSvc,
		publisherSvc: publisherSvc,
		cfg:          cfg,
		logger:       logger,
	}
}

func (s *Service) createPolling(ctx context.Context) {
	s.logger.Info("start polling initialization")

	s.botSvc.Start(ctx)
}

func (s *Service) createWebhook(ctx context.Context) error {
	s.logger.Info("start webhook initialization", zap.String("address", s.cfg.Bot.Addr))

	var err error
	_, err = s.botSvc.SetWebhook(ctx, &bot.SetWebhookParams{
		URL:                s.cfg.Bot.WebhookURL,
		DropPendingUpdates: true,
		SecretToken:        uuid.NewString(),
	})
	if err != nil {
		return err
	}

	httpServer := http.Server{
		Addr:              s.cfg.Bot.Addr,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       30 * time.Second,
		ReadHeaderTimeout: 3 * time.Second,
		Handler:           s.botSvc.WebhookHandler(),
	}

	go func() {
		err = httpServer.ListenAndServe()
		if err != nil && !errors.Is(http.ErrServerClosed, err) {
			s.logger.Fatal("failed to start http server", zap.Error(err))
		}
	}()

	s.botSvc.StartWebhook(ctx)

	return nil
}

func (s *Service) Start(ctx context.Context) error {
	if s.isStarted {
		return errors.New("already started")
	}

	var err error
	opts := []bot.Option{
		bot.WithDefaultHandler(s.Handler),
		bot.WithMiddlewares(s.defaultMiddlewares()...),
		bot.WithMessageTextHandler("/start", bot.MatchTypePrefix, s.StartCommand),
	}

	if s.cfg.Service.Environment != constants.ServiceEnvironmentProd {
		opts = append(opts, bot.WithDebug())
	}

	s.botSvc, err = bot.New(s.cfg.Bot.Token, opts...)
	if err != nil {
		return err
	}

	if s.cfg.Bot.PollingMode {
		s.logger.Info("start bot polling mode")
		s.createPolling(ctx)
	} else {
		s.logger.Info("start bot webhook mode")
		err = s.createWebhook(ctx)
		if err != nil {
			return err
		}
	}

	s.isStarted = true

	return nil
}

func (s *Service) getOrCreateUser(user *models.User, referralID string) (domain.UserID, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second) //nolint:mnd
	defer cancel()

	currentUser, err := s.userSvc.GetUserByTelegramID(ctx, domain.TelegramID(user.ID))
	if err != nil && !errors.Is(err, domain.ErrEntityNotFound) {
		return 0, err
	}

	if currentUser.Status == domain.UserStatusBanned {
		return 0, domain.ErrUserIsBanned
	}

	if currentUser.Status != domain.UserStatusActive {
		err = s.publisherSvc.UsersProfileUpdateSend(ctx, &v1Event.UserProfileUpdateEvent{
			Identifier: &v1Event.UserProfileUpdateEvent_TelegramID{TelegramID: user.ID},
			UserStatus: utils.Ptr(v1Event.UserStatus_UserStatusActive),
		})
		if err != nil {
			s.logger.Info("UsersProfileUpdateSend failed", zap.Error(err), zap.Any("telegramID", user.ID))
		}

		return currentUser.ID, nil
	}

	if currentUser.ID > 0 {
		return currentUser.ID, nil
	}

	req := domain.CreateTelegramUserRequest{
		TelegramID:   domain.TelegramID(user.ID),
		FirstName:    user.FirstName,
		UserName:     user.Username,
		UserLanguage: domain.UserLanguage(user.LanguageCode),
		IsPremium:    user.IsPremium,
		ReferralCode: generate.Code(generate.ReferralCodeLength),
	}
	userID, err := s.repo.CreateTelegramUser(ctx, req)
	if err != nil {
		return 0, err
	}

	if referralID != "" {
		err = s.publisherSvc.ReferralsInvitedCreateSend(ctx, &v1Event.ReferralUserInvited{
			Username:     req.GetUsername(),
			ReferralCode: referralID,
			UserId:       uint64(userID),
			IsPremium:    user.IsPremium,
		})
		if err != nil {
			s.logger.Info("ReferralsInvitedCreateSend: create invited reward", zap.Error(err))
		}
	}

	return userID, nil
}

func (s *Service) Stop() {
	if s.botSvc != nil {
		_, _ = s.botSvc.Close(context.Background())
	}
}
