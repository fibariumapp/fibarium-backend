package anton

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"tma-backend/internal/domain"

	"fibarium/go-kit/log"
	"go.uber.org/zap"

	"github.com/go-resty/resty/v2"
	"github.com/pkg/errors"
)

var ErrFromTonCenter = errors.New("error from ton center api")

const (
	defaultRetryCount = 3
	defaultTimeout    = 30 * time.Second
)

type Config struct {
	URL string
}

type Service struct {
	logger *log.Logger
	client *resty.Client
}

func NewService(cfg Config, logger *log.Logger) *Service {
	client := resty.New()
	client.SetRetryCount(defaultRetryCount)
	client.SetRetryWaitTime(5 * time.Second) //nolint:mnd
	client.SetTimeout(defaultTimeout)
	client.SetBaseURL(cfg.URL)
	client.SetHeaders(map[string]string{
		"Content-Type": "application/json",
		"Accept":       "application/json",
	})

	return &Service{
		client: client,
		logger: logger,
	}
}

func (s *Service) GetNftItemOwner(ctx context.Context, req domain.NFTItemDataRequest) ([]domain.NFTItemData, error) {
	queryParams := map[string]string{
		"minter_address": req.MinterAddress,
		"limit":          req.GetLimit(),
	}

	if req.OwnerAddress != "" {
		queryParams["owner_address"] = req.OwnerAddress
	}

	var data root
	resp, err := s.client.R().
		SetContext(ctx).
		SetQueryParams(queryParams).
		SetResult(&data).
		SetBody(data).
		Get("/api/v0/accounts")
	if err != nil {
		return nil, fmt.Errorf("GetNftItems: failed to send request %w", err)
	}

	if resp.StatusCode() != http.StatusOK {
		if resp.StatusCode() == http.StatusTooManyRequests {
			return nil, domain.ErrExternalServiceRateLimit
		}

		s.logger.Info("GetNftItems: error in response", zap.Any("req", queryParams), zap.ByteString("resp", resp.Body()), zap.Int("status_code", resp.StatusCode()))
		return nil, ErrFromTonCenter
	}

	if len(data.Results) == 0 {
		return nil, nil
	}

	items := make([]domain.NFTItemData, len(data.Results))
	for i := range data.Results {
		items[i] = domain.NFTItemData{
			MinterAddress: req.MinterAddress,
			ItemAddress:   data.Results[i].Address.Hex,
			OwnerAddress:  data.Results[i].OwnerAddress.Hex,
		}
	}

	return items, nil
}
