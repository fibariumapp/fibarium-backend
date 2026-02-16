package config

import (
	"tma-backend/internal/provider/redis"
	"tma-backend/internal/services/chats"
	"tma-backend/internal/services/toncenter"
	"tma-backend/pkg/config"

	"fibarium/go-kit/database/pgkit"
	"fibarium/go-kit/log"
	"fibarium/go-kit/monitoring"
	"fibarium/go-kit/queue/nats"

	"github.com/kelseyhightower/envconfig"
)

type Sentry struct {
	URL     string
	Enabled bool
}

type TonAPI struct {
	URL   string `split_words:"true" default:"https://tonapi.io"`
	Token string `split_words:"true"`
}

type Config struct {
	ChatBot         chats.Config      `split_words:"true"`
	StaticFile      config.StaticFile `split_words:"true"`
	Service         config.Service
	Frens           config.Frens
	Bot             config.Bot
	Swagger         config.Swagger
	Redis           redis.Config
	TonCenter       toncenter.Config `split_words:"true"`
	TonAPI          TonAPI           `split_words:"true"`
	Sentry          Sentry
	Cors            config.Cors
	Logger          log.Config
	Auth            config.Auth
	Database        pgkit.Config
	DatabaseIndexer pgkit.Config `split_words:"true"`
	DatabaseChats   pgkit.Config `split_words:"true"`
	Monitoring      monitoring.Config
	Rest            config.Rest
	Nats            nats.Config
}

func LoadConfig() (*Config, error) {
	var cfg Config
	err := envconfig.Process("", &cfg)
	if err != nil {
		return nil, err
	}

	return &cfg, nil
}
