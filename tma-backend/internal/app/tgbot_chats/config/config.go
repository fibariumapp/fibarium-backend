package config

import (
	"tma-backend/pkg/config"

	"fibarium/go-kit/database/pgkit"
	"fibarium/go-kit/log"

	"github.com/kelseyhightower/envconfig"
	"fibarium/go-kit/queue/nats"
)

type Config struct {
	Service         config.Service
	ChatBot         config.Bot `split_words:"true"`
	Logger          log.Config
	Database        pgkit.Config
	DatabaseIndexer pgkit.Config `split_words:"true"`
	DatabaseChats   pgkit.Config `split_words:"true"`
	Rest            config.Rest
	Nats            nats.Config
}

func LoadConfig() (Config, error) {
	var cfg Config
	err := envconfig.Process("", &cfg)
	return cfg, err
}
