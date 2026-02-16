package payments

import (
	"context"

	"tma-backend/internal/domain"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"
)

func (s *Service) CreateWithdrawals(ctx context.Context, req domain.CreateWithdrawalOrderRequest) (domain.WithdrawalID, error) {
	tx, err := s.repo.GetConnection().BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return domain.WithdrawalID(uuid.Nil), err
	}
	defer func() {
		if err != nil {
			s.logger.Info("CreateWithdrawals: Rollback transaction with reason", zap.Error(err))
			_ = tx.Rollback(ctx)
		}
	}()

	return domain.WithdrawalID{}, nil
}
