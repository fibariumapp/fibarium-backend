package postgres

import (
	"context"
	"database/sql"
	"errors"

	"tma-backend/internal/domain"
	"tma-backend/pkg/utils"

	"github.com/jackc/pgx/v5"
)

func (r *Repo) CreateWithdrawalOrder(ctx context.Context, req domain.CreateWithdrawalOrderRequest) error {
	const query = `insert into withdrawal_orders (id, user_id, currency_id, user_address, amount, status) values ($1, $2, $3, $4, $5, $6)`

	_, err := r.db.Exec(ctx, query, utils.NewID(), req.UserID, req.CurrencyID, req.UserAddress, req.Amount, domain.WithdrawalStatusActive)
	return err
}

func (r *Repo) GetWithdrawalOrderByID(ctx context.Context, id domain.WithdrawalID) (domain.WithdrawalOrder, error) {
	const query = `select wo.id, wo.user_id, wo.user_address, wo.amount, wo.status, wo.hash, wo.completed_at, c.id, c.name, c.symbol, c.type, c.active_for_withdrawals, c.price_usd, c.chain_id from withdrawal_orders as wo
	left join currencies c on c.id = wo.currency_id where wo.id = $1`

	var entity domain.WithdrawalOrder
	var hash sql.NullString
	var completedAt sql.NullTime
	err := r.db.QueryRow(ctx, query, id).Scan(
		&entity.ID, &entity.UserID, &entity.UserAddress, &entity.Amount, &entity.Status, &hash, &completedAt,
		&entity.Currency.ID, &entity.Currency.Name, &entity.Currency.Symbol, &entity.Currency.Type,
		&entity.Currency.ActiveForWithdrawals, &entity.Currency.PriceUSD, &entity.Currency.ChainID,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return entity, domain.ErrEntityNotFound
		}

		return entity, err
	}

	if hash.Valid {
		entity.Hash = &hash.String
	}

	if completedAt.Valid {
		entity.CompletedAt = &completedAt.Time
	}

	return entity, nil
}
