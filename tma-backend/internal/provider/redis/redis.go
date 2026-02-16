package redis

import (
	"context"

	"fibarium/go-kit/log"

	"github.com/pkg/errors"
	"github.com/redis/go-redis/v9"
)

type Config struct {
	Addr     string `required:"true" default:"localhost:6379"`
	Password string `required:"true"`
	Database int    `required:"true" default:"0"`
}

type Ready interface {
	NotifyOne()
	ShutdownBlock()
	IncrementExpect()
}

func New(ctx context.Context, ready Ready, conf Config) (*redis.Client, error) {
	ready.IncrementExpect()

	client := redis.NewClient(&redis.Options{
		Addr:     conf.Addr,
		DB:       conf.Database,
		Password: conf.Password,
	})

	_, err := client.Ping(ctx).Result()
	if err != nil {
		return nil, errors.WithMessage(err, "couldn't connect to redis")
	}

	ready.NotifyOne()

	return client, nil
}

type Repo struct {
	logger *log.Logger
	client *redis.Client
}

func NewRepo(logger *log.Logger, client *redis.Client) *Repo {
	return &Repo{
		logger: logger,
		client: client,
	}
}
