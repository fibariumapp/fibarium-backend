package tgapp_auth

import (
	"context"

	"fibarium/go-kit/log"
	"tma-backend/internal/domain"
	"tma-backend/internal/pkg/rest/v1"
	"tma-backend/pkg/auth"
	"tma-backend/pkg/config"
)

var _ rest.SecurityHandler = (*Service)(nil)

type repoRedis interface {
	GetTelegramAccessToken(ctx context.Context, token string) (domain.UserID, error)
}

type authSvc interface {
	GetTelegramMiniAppToken(ctx context.Context, token string) (domain.UserID, error)
}

type Service struct {
	authSvc authSvc
	logger  *log.Logger
	cfg     config.Auth
}

func New(
	cfg config.Auth,
	authSvc authSvc,
	logger *log.Logger,
) *Service {
	return &Service{
		cfg:     cfg,
		authSvc: authSvc,
		logger:  logger,
	}
}

func (u *Service) HandleAuthToken(ctx context.Context, _ string, token rest.AuthToken) (context.Context, error) {
	userID, err := u.authSvc.GetTelegramMiniAppToken(ctx, token.Token)
	if err != nil {
		return ctx, auth.ErrUnauthorized
	}

	if userID == 0 {
		return ctx, auth.ErrUnauthorized
	}

	ctx = auth.CtxWithSessionUser(ctx, &domain.UserSession{UserID: userID})
	return ctx, nil
}
