package payments

import (
	"context"
	"time"

	"tma-backend/internal/domain"
	currencyList "tma-backend/internal/services/preload/currencies"
	"tma-backend/internal/services/preload/shops"
)

func (s *Service) preloadItemsForPayments(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()

	currenciesPreload, err := currencyList.GetCurrencies(s.cfg.ServiceEnvironment)
	if err != nil {
		return err
	}
	err = s.repo.CreateCurrencies(ctx, currenciesPreload...)
	if err != nil {
		return err
	}

	currencies, err := s.repo.GetCurrencyList(ctx, domain.GetCurrencyListRequest{})
	if err != nil {
		return err
	}
	for i := range currencies {
		s.currencyCache.Add(currencies[i].Type, currencies[i])
	}

	shopItems, err := shops.GetSpinnerShopItemList(s.cfg.ServiceEnvironment)
	if err != nil {
		return err
	}

	err = s.repo.CreateShopItemList(ctx, shopItems...)
	if err != nil {
		return err
	}

	return nil
}
