package postgres_test

import (
	"context"
	"time"

	"tma-backend/internal/domain"

	"github.com/google/uuid"
)

func (s *TestSuite) TestGetShopItemByID() {
	s.Run("test GetShopItemByID: buy 3 spins with positive case", func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()

		item, err := s.repo.GetShopItemByID(ctx, domain.ShopItemID(uuid.MustParse("0196bb11-02ef-77c8-8ec6-342ad1fd7078")))
		s.NoError(err)
		s.NotEmpty(item.Name)
		s.NotEmpty(item.Description)
		s.True(item.Price > 0)
		s.Equal(domain.ShopItemStatusActive, item.Status)
		s.Equal(domain.ShopItemCategorySpinner, item.Category)
		s.Equal(domain.CurrencyTypeXTR, item.Currency.Type)
		s.Equal(domain.GameSpinsCount(3), item.Data.(domain.ShopItemSpinnerPayload).Count)
	})
}
