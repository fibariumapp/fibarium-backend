package config

import (
	"tma-backend/internal/provider/redis"
	"tma-backend/pkg/config"

	"fibarium/go-kit/database/pgkit"
	"fibarium/go-kit/log"
	"fibarium/go-kit/queue/nats"

	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	StaticFile      config.StaticFile `split_words:"true"`
	Service         config.Service
	Bot             config.Bot
	Redis           redis.Config
	Logger          log.Config
	Database        pgkit.Config
	DatabaseIndexer pgkit.Config `split_words:"true"`
	Nats            nats.Config
}

func LoadConfig() (Config, error) {
	var cfg Config
	err := envconfig.Process("", &cfg)
	return cfg, err
}
