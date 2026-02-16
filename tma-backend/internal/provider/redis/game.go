package redis

import (
	"context"
	"errors"
	"fmt"

	"tma-backend/internal/domain"

	"github.com/redis/go-redis/v9"
)

func getUserCountActionKey(userID domain.UserID) string {
	return fmt.Sprintf("user:%d:actions", userID)
}

func (r *Repo) UpdateUserCountAction(ctx context.Context, userID domain.UserID, action string) (uint32, error) {
	newValue, err := r.client.HIncrBy(ctx, getUserCountActionKey(userID), action, 1).Result()
	if err != nil {
		return 0, err
	}

	return uint32(newValue), nil //nolint:gosec
}

func (r *Repo) UpdateUserCountActionWithCount(ctx context.Context, userID domain.UserID, action string, count int64) (uint32, error) {
	newValue, err := r.client.HIncrBy(ctx, getUserCountActionKey(userID), action, count).Result()
	if err != nil {
		return 0, err
	}

	return uint32(newValue), nil //nolint:gosec
}

func (r *Repo) GetUserCountAction(ctx context.Context, userID domain.UserID, action string) (uint32, error) {
	count, err := r.client.HGet(ctx, getUserCountActionKey(userID), action).Uint64()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return 0, nil
		}
		return 0, err
	}

	return uint32(count), nil //nolint:gosec
}

func (r *Repo) DeleteUserCountAction(ctx context.Context, userID domain.UserID, action string) (int64, error) {
	key := getUserCountActionKey(userID)

	exists, err := r.client.HExists(ctx, key, action).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return 0, nil
		}

		return 0, err
	}

	if exists {
		_, err = r.client.HDel(ctx, key, action).Result()
		if err != nil {
			return 0, err
		}
	}

	return 0, nil
}
