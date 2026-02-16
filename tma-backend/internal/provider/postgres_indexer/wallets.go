package postgres_indexer //nolint:revive,stylecheck

import (
	"context"
	"errors"
	"fmt"

	"tma-backend/internal/domain"

	"github.com/jackc/pgx/v5"
)

func (r *Repo) CreateTonWallet(ctx context.Context, req domain.CreateTonWalletRequest) error {
	_, err := r.db.Exec(ctx, `
		insert into ton_wallets(user_id, telegram_id, wallet, raw_wallet, is_custodial, is_telegram_wallet) values ($1, $2, $3, $4, $5, $6) on conflict do nothing
	`, req.UserID, req.TelegramID, req.Wallet, req.RawWallet, req.IsCustodial, req.IsTelegramWallet)
	if err != nil {
		return fmt.Errorf("create ton wallet: %w", err)
	}

	return nil
}

func (r *Repo) GetUserTonWallet(ctx context.Context, userID domain.UserID) (string, error) {
	var wallet string
	err := r.db.QueryRow(ctx, `select wallet from ton_wallets where user_id = $1 and is_telegram_wallet = true limit 1`, userID).
		Scan(&wallet)
	switch {
	default:
		return "", err
	case errors.Is(err, pgx.ErrNoRows):
		return "", domain.ErrEntityNotFound
	case err == nil:
	}

	return wallet, nil
}

func (r *Repo) GetUserByRawWallet(ctx context.Context, rawWallet string) (domain.TonWalletUser, error) {
	entity := domain.TonWalletUser{RawWallet: rawWallet}
	err := r.db.QueryRow(ctx, `select user_id, telegram_id, wallet from ton_wallets where raw_wallet = $1 and is_telegram_wallet = true limit 1`, rawWallet).
		Scan(&entity.UserID, &entity.TelegramID, &entity.Wallet)
	switch {
	default:
		return entity, err
	case errors.Is(err, pgx.ErrNoRows):
		return entity, domain.ErrEntityNotFound
	case err == nil:
	}

	return entity, nil
}

func (r *Repo) GetWallets(ctx context.Context) ([]string, error) {
	rows, err := r.db.Query(ctx, `select raw_wallet from ton_wallets`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entities []string
	for rows.Next() {
		var entity string
		err = rows.Scan(&entity)
		if err != nil {
			return nil, err
		}

		entities = append(entities, entity)
	}

	err = rows.Err()
	if err != nil {
		return nil, err
	}

	return entities, nil
}
