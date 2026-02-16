package redis

import (
	"context"
	"errors"
	"fmt"
	"time"

	tgDomain "tma-backend/internal/domain"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

const (
	tgUserPrefix        = "tg:"
	tgAccessTokenPrefix = "tg-token:"
)

func (r *Repo) StoreTelegramUser(
	ctx context.Context,
	telegramID int64, internalUserID tgDomain.UserID,
	ttl time.Duration,
) error {
	key := fmt.Sprintf("%s%d", tgUserPrefix, telegramID)
	return r.client.Set(ctx, key, uint64(internalUserID), ttl).Err()
}

func (r *Repo) GetTelegramUser(ctx context.Context, telegramID int64) (tgDomain.UserID, error) {
	key := fmt.Sprintf("%s%d", tgUserPrefix, telegramID)

	userID, err := r.client.Get(ctx, key).Uint64()
	switch {
	default:
		return 0, err
	case errors.Is(err, redis.Nil):
		return 0, nil
	case err == nil:
	}

	return tgDomain.UserID(userID), nil
}

func (r *Repo) CreateTelegramAccessToken(
	ctx context.Context, tgUserID tgDomain.UserID, token uuid.UUID, ttl time.Duration,
) error {
	key := fmt.Sprintf("%s%s", tgAccessTokenPrefix, token.String())
	return r.client.Set(ctx, key, uint64(tgUserID), ttl).Err()
}

func (r *Repo) GetTelegramAccessToken(ctx context.Context, token string) (tgDomain.UserID, error) {
	key := fmt.Sprintf("%s%s", tgAccessTokenPrefix, token)

	userID, err := r.client.Get(ctx, key).Uint64()
	switch {
	default:
		return 0, err
	case errors.Is(err, redis.Nil):
		return 0, nil
	case err == nil:
	}

	return tgDomain.UserID(userID), nil
}
