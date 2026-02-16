package config

import (
	"time"

	"fibarium/go-kit/constants"
	"fibarium/go-kit/database/pgkit"
	"fibarium/go-kit/log"
	"fibarium/go-kit/monitoring"

	"github.com/kelseyhightower/envconfig"
)

type Rest struct {
	Addr              string        `required:"true" default:":9000"`
	WriteTimeout      time.Duration `split_words:"true" required:"true" default:"10s"`
	ReadTimeout       time.Duration `split_words:"true" required:"true" default:"10s"`
	IdleTimeout       time.Duration `split_words:"true" required:"true" default:"1m"`
	ReadHeaderTimeout time.Duration `split_words:"true" required:"true" default:"1s"`
	ProcessTimeout    time.Duration `split_words:"true" required:"true" default:"10s"`
}

type Service struct {
	Environment constants.ServiceEnvironment `default:"local"`
}

type Static struct {
	BaseURL string        `split_words:"true" required:"true"`
	Cache   time.Duration `default:"24h"`
}

type Config struct {
	Service    Service
	Static     Static
	Logger     log.Config
	Database   pgkit.Config
	Monitoring monitoring.Config
	Rest       Rest
}

func LoadConfig() (*Config, error) {
	var cfg Config
	err := envconfig.Process("", &cfg)
	if err != nil {
		return nil, err
	}

	return &cfg, nil
}
