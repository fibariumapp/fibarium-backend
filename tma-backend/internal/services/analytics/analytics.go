package analytics

import (
	"runtime"

	"tma-backend/pkg/config"

	"github.com/posthog/posthog-go"
)

type Analytics struct {
	client posthog.Client
	cfg    config.Posthog
}

func New(cfg config.Posthog) (*Analytics, error) {
	client, err := posthog.NewWithConfig(
		cfg.ApiKey,
		posthog.Config{
			Endpoint: "https://eu.posthog.com",
		},
	)
	if err != nil {
		return nil, err
	}

	return &Analytics{
		cfg:    cfg,
		client: client,
	}, nil
}

func (a *Analytics) Close() error {
	if a.client == nil {
		return nil
	}

	return a.client.Close()
}

func (a *Analytics) Capture(event string, properties map[string]interface{}) error {
	if a.cfg.Enabled == false {
		return nil
	}

	props := posthog.NewProperties().
		Set("os", runtime.GOOS).
		Set("arch", runtime.GOARCH).
		Set("go_version", runtime.Version())

	if properties != nil {
		for key, value := range properties {
			props = props.Set(key, value)
		}
	}

	return a.client.Enqueue(posthog.Capture{
		DistinctId: "0",
		Event:      event,
		Properties: props,
	})
}
