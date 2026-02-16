package postgres_indexer_test

import (
	"context"
	"math/rand/v2"
	"time"

	"tma-backend/internal/domain"

	"github.com/google/uuid"
)

func createTonWalletRequest() domain.CreateTonWalletRequest {
	return domain.CreateTonWalletRequest{
		UserID:           domain.UserID(rand.Uint32()),
		TelegramID:       domain.TelegramID(rand.Int32()),
		Wallet:           uuid.NewString(),
		RawWallet:        uuid.NewString(),
		IsCustodial:      true,
		IsTelegramWallet: true,
	}
}

func (s *TestSuite) TestCreateTonWallet() {
	s.Run("successful create ton wallet", func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()

		req := createTonWalletRequest()
		err := s.repo.CreateTonWallet(ctx, req)
		s.NoError(err)

		wallet, err := s.repo.GetUserTonWallet(ctx, req.UserID)
		s.NoError(err)
		s.Equal(req.Wallet, wallet)
	})
}
