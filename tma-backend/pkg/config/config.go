package config

import (
	"fmt"
	"time"

	"fibarium/go-kit/constants"
)

type Service struct {
	Environment constants.ServiceEnvironment `default:"local"`
}

type StaticFile struct {
	BaseURL string `split_words:"true" required:"true"`
}

func (s StaticFile) GetBaseBadgeURL() string {
	return fmt.Sprintf("%s/badges/", s.BaseURL)
}

type Swagger struct {
	Addr          string `default:":9003"`
	FilePath      string `split_words:"true" default:"api/botv1/swagger.yml"`
	PrefixPathURL string `split_words:"true" default:"/api2"`
	Enabled       bool   `default:"false"`
}

func (p Swagger) IsValid() bool {
	return len(p.Addr) > 0 && len(p.FilePath) > 0
}

type Rest struct {
	Addr              string        `required:"true" default:":9000"`
	WriteTimeout      time.Duration `split_words:"true" required:"true" default:"10s"`
	ReadTimeout       time.Duration `split_words:"true" required:"true" default:"10s"`
	IdleTimeout       time.Duration `split_words:"true" required:"true" default:"1m"`
	ReadHeaderTimeout time.Duration `split_words:"true" required:"true" default:"1s"`
	ProcessTimeout    time.Duration `split_words:"true" required:"true" default:"5s"`
}

type Auth struct {
	Secret               string        `split_words:"true" required:"true" default:"secret"`
	Issuer               string        `default:"fibarium"`
	Audience             string        `default:"fibarium-users"`
	CookieDomain         string        `split_words:"true" required:"true"` // domain for cookie
	AccessTokenDuration  time.Duration `split_words:"true" required:"true" default:"10m"`
	RefreshTokenDuration time.Duration `split_words:"true" required:"true" default:"48h"`
	RefreshCap           int           `split_words:"true" required:"true" default:"5"`
	FingerprintEnabled   bool          `split_words:"true" required:"true" default:"true"`
}

func (a Auth) String() string {
	return fmt.Sprintf("Issuer: %s, Audience: %s, CookieDomain: %s, AccessTokenDuration: %s, RefreshTokenDuration: %s, RefreshCap: %d, FingerprintEnabled: %v",
		a.Issuer, a.Audience, a.CookieDomain, a.AccessTokenDuration, a.RefreshTokenDuration, a.RefreshCap, a.FingerprintEnabled)
}

type Cors struct {
	AllowedOrigins   []string `split_words:"true"`                 // origins that the server allows
	AllowedMethods   []string `split_words:"true" required:"true"` // separated list of methods that the server allows
	AllowedHeaders   []string `split_words:"true" required:"true"` // separated list of headers that the server allows
	ExposedHeaders   []string `split_words:"true"`                 // separated list of headers that clients are allowed to access from a response
	MaxAge           int      `split_words:"true" default:"300"`   // tells the browser how long (in seconds) to cache the response to the preflight request
	AllowCredentials bool     `split_words:"true" required:"true"`
	Debug            bool     `split_words:"false"`
}

type Bot struct {
	Token       string `split_words:"true" required:"true"`
	MiniAppURL  string `split_words:"true" required:"false"`
	WebhookURL  string `split_words:"true" required:"false"`
	Addr        string `default:":9005"`
	PollingMode bool   `split_words:"true" default:"false"`
}

func (b *Bot) IsValid() bool {
	return len(b.Token) > 0
}

type Posthog struct {
	ApiKey  string `split_words:"true"`
	Enabled bool   `default:"false"`
}

func (p Posthog) IsValid() bool {
	return len(p.ApiKey) > 0
}

type Frens struct {
	Collection string `split_words:"true" required:"true"`
}
