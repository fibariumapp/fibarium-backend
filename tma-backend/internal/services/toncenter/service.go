package toncenter

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"tma-backend/internal/domain"

	"fibarium/go-kit/log"

	"github.com/go-resty/resty/v2"
	"github.com/pkg/errors"
	"go.uber.org/zap"
	"golang.org/x/time/rate"
)

var ErrFromTonCenter = errors.New("error from ton center api")

const (
	defaultRetryCount = 3
	defaultTimeout    = 30 * time.Second
)

type Config struct {
	URL    string `default:"https://toncenter.com"`
	APIKey string `split_words:"true"`
	RPS    int    `default:"1"`
}

type Service struct {
	logger  *log.Logger
	client  *resty.Client
	limiter *rate.Limiter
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
	if cfg.APIKey != "" {
		client.SetHeader("X-API-Key", cfg.APIKey)
	}

	return &Service{
		client:  client,
		logger:  logger,
		limiter: rate.NewLimiter(rate.Limit(cfg.RPS), 1),
	}
}

func (s *Service) GetNftItemOwner(ctx context.Context, req domain.NFTItemDataRequest) ([]domain.NFTItemData, error) {
	err := s.limiter.Wait(ctx)
	if err != nil {
		return nil, err
	}

	queryParams := map[string]string{
		"collection_address": req.MinterAddress,
		"limit":              req.GetLimit(),
		"offset":             req.GetOffset(),
	}

	if req.OwnerAddress != "" {
		queryParams["owner_address"] = req.OwnerAddress
	}

	var data nftRoot
	resp, err := s.client.R().
		SetContext(ctx).
		SetQueryParams(queryParams).
		SetResult(&data).
		SetBody(data).
		Get("/api/v3/nft/items")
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

	if len(data.Items) == 0 {
		return nil, nil
	}

	items := make([]domain.NFTItemData, len(data.Items))
	for i := range data.Items {
		items[i] = domain.NFTItemData{
			MinterAddress: strings.ToLower(data.Items[i].CollectionAddress),
			ItemAddress:   strings.ToLower(data.Items[i].Address),
			OwnerAddress:  strings.ToLower(data.Items[i].OwnerAddress),
		}
	}

	return items, nil
}

func (s *Service) GetJettonWallet(ctx context.Context, owner, token string) (*domain.Jetton, error) {
	err := s.limiter.Wait(ctx)
	if err != nil {
		return nil, err
	}

	queryParams := map[string]string{
		"owner_address":  owner,
		"jetton_address": token,
		"limit":          "1",
		"offset":         "0",
	}

	var data jettonWalletRoot
	resp, err := s.client.R().
		SetContext(ctx).
		SetQueryParams(queryParams).
		SetResult(&data).
		SetBody(data).
		Get("/api/v3/jetton/wallets")
	if err != nil {
		return nil, fmt.Errorf("GetJettonWallet: failed to send request %w", err)
	}

	if resp.StatusCode() != http.StatusOK {
		if resp.StatusCode() == http.StatusTooManyRequests {
			return nil, domain.ErrExternalServiceRateLimit
		}

		s.logger.Info("GetJettonWallet: error in response", zap.Any("req", queryParams), zap.ByteString("resp", resp.Body()), zap.Int("status_code", resp.StatusCode()))
		return nil, ErrFromTonCenter
	}

	if len(data.Items) == 0 {
		return nil, nil
	}

	return &domain.Jetton{
		TokenAddress: token,
		OwnerAddress: owner,
		Balance:      data.Items[0].Balance,
	}, nil
}
