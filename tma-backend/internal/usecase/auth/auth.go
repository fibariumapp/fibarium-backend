package auth

import (
	"context"
	"time"

	"tma-backend/internal/domain"
	"tma-backend/pkg/config"

	"fibarium/go-kit/constants"
	v1Event "fibarium/go-kit/events/v1"
	"fibarium/go-kit/log"
	v1 "fibarium/notification/pkg/api/notification/v1"

	"github.com/google/uuid"
	"github.com/hashicorp/golang-lru/v2/expirable"
)

const (
	userSessionCacheSize = 5000
)

type repo interface {
	GetTelegramUserByTelegramID(ctx context.Context, telegramID domain.TelegramID) (domain.TelegramUser, error)
	CreateTelegramUser(ctx context.Context, req domain.CreateTelegramUserRequest) (domain.UserID, error)
	GetPropertyByType(ctx context.Context, propertyType domain.PropertyType) (domain.Task, error)
	CreateDailyTaskForUser(ctx context.Context, PropertyType domain.PropertyType, userID domain.UserID) (domain.BindTask, error)
	CreateTaskForUser(ctx context.Context, PropertyType domain.PropertyType, userID domain.UserID) (domain.BindTask, error)

	UpdateUserInfo(ctx context.Context, req domain.UpdateUserInfoRequest) error
}

type repoRedis interface {
	GetTelegramAccessToken(ctx context.Context, token string) (domain.UserID, error)
	CreateTelegramAccessToken(ctx context.Context, tgUserID domain.UserID, token uuid.UUID, ttl time.Duration) error
}

type Usecase interface {
	CreateLogin(ctx context.Context, payload string) (domain.UserAuth, error)
	CreateTelegramMiniAppToken(ctx context.Context, userID domain.UserID) (string, error)
	GetTelegramMiniAppToken(ctx context.Context, token string) (domain.UserID, error)
}

type publisherSvc interface {
	NotificationPersonalMsgSend(ctx context.Context, data *v1.NotificationEvent) error
	NotificationInternalMsgSend(_ context.Context, data *v1.NotificationEvent) error
	ReferralsInvitedCreateSend(_ context.Context, data *v1Event.ReferralUserInvited) error
	UsersProfileUpdateSend(_ context.Context, data *v1Event.UserProfileUpdateEvent) error
}

type Config struct {
	BotToken    string
	Environment constants.ServiceEnvironment
	Auth        config.Auth
}

type Service struct {
	repo         repo
	repoRedis    repoRedis
	publisherSvc publisherSvc
	logger       *log.Logger
	userByToken  *expirable.LRU[string, domain.UserID]
	cfg          Config
}

func New(
	repo repo,
	repoRedis repoRedis,
	publisherSvc publisherSvc,
	cfg Config,
	logger *log.Logger,
) Usecase {
	return &Service{
		cfg:          cfg,
		repo:         repo,
		repoRedis:    repoRedis,
		publisherSvc: publisherSvc,
		logger:       logger,
		userByToken:  expirable.NewLRU[string, domain.UserID](userSessionCacheSize, nil, sessionTTL),
	}
}
