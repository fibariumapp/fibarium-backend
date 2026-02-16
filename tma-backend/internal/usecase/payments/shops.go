package payments

import (
	"context"

	"tma-backend/internal/domain"
)

func (s *Service) GetShopItemList(ctx context.Context, req domain.GetShopItemListRequest, currencyType domain.CurrencyType) ([]domain.ShopItem, error) {
	if currencyType > domain.CurrencyTypeUnknown {
		currency, ok := s.currencyCache.Get(currencyType)
		if !ok {
			return nil, ErrCurrencyNotFound
		}
		req.CurrencyID = currency.ID
	}

	items, err := s.repo.GetShopItemList(ctx, req)
	if err != nil {
		return nil, err
	}

	return items, nil
}
