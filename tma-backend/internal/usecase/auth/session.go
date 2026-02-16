package auth

import (
	"context"
	"fmt"
	"time"

	"tma-backend/internal/domain"
	"tma-backend/pkg/alarm"
	"tma-backend/pkg/utils"

	"github.com/google/uuid"
	"github.com/pkg/errors"
)

const (
	sessionTTL = time.Hour
)

func (s *Service) CreateTelegramMiniAppToken(ctx context.Context, userID domain.UserID) (string, error) {
	accessToken := uuid.New()
	err := s.repoRedis.CreateTelegramAccessToken(ctx, userID, accessToken, sessionTTL)
	if err != nil {
		_ = s.publisherSvc.NotificationInternalMsgSend(ctx, alarm.ErrorMessage("auth service CreateTelegramMiniAppToken: redis.CreateTelegramAccessToken", err.Error()))
		return "", errors.WithMessage(err, "failed to create access token TMA")
	}

	return accessToken.String(), nil
}

func (s *Service) GetTelegramMiniAppToken(ctx context.Context, token string) (domain.UserID, error) {
	userID, ok := s.userByToken.Get(token)
	if ok {
		return userID, nil
	}

	var err error
	userID, err = s.repoRedis.GetTelegramAccessToken(ctx, token)
	if err != nil {
		_ = utils.SendInternalErrorMessage(s.publisherSvc, fmt.Sprintf("auth service GetTelegramMiniAppToken: redis.GetTelegramMiniAppToken %s", err.Error()))

		return 0, domain.ErrEntityNotFound
	}

	if userID > 0 {
		s.userByToken.Add(token, userID)
		return userID, nil
	}

	return 0, domain.ErrEntityNotFound
}
