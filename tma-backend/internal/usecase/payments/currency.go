package payments

import (
	"context"

	"tma-backend/internal/domain"
)

func (s *Service) GetCurrencyList(ctx context.Context, req domain.GetCurrencyListRequest) ([]domain.Currency, error) {
	return s.repo.GetCurrencyList(ctx, req)
}
