package postgres

import (
	"context"

	"tma-backend/internal/domain"

	"github.com/jackc/pgx/v5"
)

func (r *Repo) CreateGodClean(ctx context.Context, userID domain.UserID) error {
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback(ctx)
		}
	}()

	_, err = tx.Exec(ctx, `delete from user_properties_daily_tasks where user_id = $1`, userID)
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, `delete from user_properties where user_id = $1`, userID)
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, `delete from user_points_history where user_id = $1`, userID)
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, `delete from ts_user_balance_history where user_id = $1`, userID)
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *Repo) CreateGodCleanByTelegramID(ctx context.Context, telegramID domain.TelegramID) error {
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback(ctx)
		}
	}()

	var userID domain.UserID
	err = tx.QueryRow(ctx, `select id from users where telegram_id = $1`, telegramID).Scan(&userID)
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, `delete from user_properties_daily_tasks where user_id = $1`, userID)
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, `delete from user_properties where user_id = $1`, userID)
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, `delete from ts_user_balance_history where user_id = $1`, userID)
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, `delete from user_points_history where user_id = $1`, userID)
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, `update user_achievements set is_claimed = false where user_id = $1`, userID)
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}
