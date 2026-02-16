package rest

import (
	"context"

	"tma-backend/internal/domain"
	"tma-backend/internal/pkg/rest/v1"

	"github.com/google/uuid"
)

func (h *Handler) GetShopItemList(ctx context.Context, params rest.GetShopItemListParams) ([]rest.ShopItem, error) {
	items, err := h.us.PaymentSvc.GetShopItemList(ctx, domain.GetShopItemListRequest{
		Category: mappingRestCategoryToLocal(params.Category),
	}, mappingRestCurrencyTypeToLocal(params.Currency.Value))
	if err != nil {
		return nil, err
	}

	return mappingShopItemArrayToRestArray(items), nil
}

func mappingRestCategoryToLocal(category rest.GetShopItemListCategory) domain.ShopItemCategory {
	switch category {
	case rest.GetShopItemListCategorySpinner:
		return domain.ShopItemCategorySpinner
	}

	return domain.ShopItemCategoryUnknown
}

func mappingRestCurrencyToLocal(currency domain.Currency) rest.Currency {
	return rest.Currency{
		Name:   currency.Name,
		Symbol: currency.Symbol,
		ID:     currency.ID,
	}
}

func mappingShopItemToRest(shopItem domain.ShopItem) rest.ShopItem {
	resp := rest.ShopItem{
		ID:          uuid.UUID(shopItem.ID),
		Currency:    mappingRestCurrencyToLocal(shopItem.Currency),
		Name:        shopItem.Name,
		Description: rest.OptString{Value: shopItem.Description, Set: shopItem.Description != ""},
		ImageURL:    rest.OptString{Value: shopItem.ImageURL, Set: shopItem.ImageURL != ""},
		Price:       shopItem.Price,
		TotalItems:  rest.OptUint32{Value: shopItem.TotalItems, Set: shopItem.TotalItems > 0},
	}

	if shopItem.TotalItems > 0 {
		resp.AvailableItems = rest.OptUint32{Value: shopItem.AvailableItems, Set: true}
	}

	if shopItem.DeadlineAt != nil && shopItem.DeadlineAt.IsZero() == false {
		resp.DeadlineAt = rest.OptInt64{Value: shopItem.DeadlineAt.UTC().Unix(), Set: true}
	}

	return resp
}

func mappingShopItemArrayToRestArray(shopItem []domain.ShopItem) []rest.ShopItem {
	if shopItem == nil {
		return nil
	}

	items := make([]rest.ShopItem, len(shopItem))
	for i := range shopItem {
		items[i] = mappingShopItemToRest(shopItem[i])
	}

	return items
}

func mappingRestCurrencyTypeToLocal(currencyType rest.CurrencyType) domain.CurrencyType {
	switch currencyType {
	case rest.CurrencyTypeXTR:
		return domain.CurrencyTypeXTR
	case rest.CurrencyTypeTON:
		return domain.CurrencyTypeTON
	case rest.CurrencyTypePoints:
		return domain.CurrencyTypePoints
	}

	return domain.CurrencyTypeUnknown
}

func mappingCurrencyArrayToRestArray(currencyList []domain.Currency) []rest.Currency {
	items := make([]rest.Currency, len(currencyList))
	for i := range currencyList {
		items[i] = mappingRestCurrencyToLocal(currencyList[i])
	}

	return items
}
