package postgres

import (
	"context"
	"database/sql"

	"tma-backend/internal/domain"

	"github.com/jackc/pgx/v5"
)

func (r *Repo) CreateTablesMapping(ctx context.Context) error {
	var count int
	err := r.db.QueryRow(ctx, `select count(*) as count from user_balances`).Scan(&count)
	if err != nil {
		return err
	}

	if count > 0 {
		return nil
	}

	currency, err := r.getCurrencyByType(ctx, domain.CurrencyTypePoints)
	if err != nil {
		return err
	}

	rowsUser, err := r.db.Query(ctx, `select id, balance_points from users`)
	if err != nil {
		return err
	}
	defer rowsUser.Close()

	var users []domain.User
	for rowsUser.Next() {
		var user domain.User
		err = rowsUser.Scan(&user.ID, &user.TotalPoints)
		if err != nil {
			return err
		}

		users = append(users, user)
	}

	err = rowsUser.Err()
	if err != nil {
		return err
	}

	rowsHistory, err := r.db.Query(ctx, `select user_id, referral_id, prop_id, prop_daily_id, reason, points, ach_id from user_points_history`)
	if err != nil {
		return err
	}
	defer rowsUser.Close()

	type userPointHistory struct {
		Reason      sql.Null[[]byte]
		ReferralID  sql.NullInt64
		PropID      sql.NullInt64
		PropDailyID sql.NullInt64
		AchID       sql.NullInt64
		UserID      domain.UserID
		Points      domain.Points
	}
	var history []userPointHistory
	for rowsHistory.Next() {
		var p userPointHistory
		err = rowsHistory.Scan(&p.UserID, &p.ReferralID, &p.PropID, &p.PropDailyID, &p.Reason, &p.Points, &p.AchID)
		if err != nil {
			return err
		}

		history = append(history, p)
	}

	err = rowsHistory.Err()
	if err != nil {
		return err
	}

	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback(ctx)
		}
	}()

	for _, user := range users {
		_, err = tx.Exec(ctx, updateUserBalanceSQL, user.ID, currency.ID, user.TotalPoints, user.TotalPoints)
		if err != nil {
			return err
		}
	}

	for _, h := range history {
		var id uint32
		var uType domain.UserBalanceHistoryType

		if h.AchID.Valid {
			id = uint32(h.AchID.Int64)
			uType = domain.UserBalanceHistoryTypeAchievement
		}

		if h.PropDailyID.Valid {
			id = uint32(h.PropDailyID.Int64)
			uType = domain.UserBalanceHistoryTypeDailyTask
		}

		if h.PropID.Valid {
			id = uint32(h.PropID.Int64)
			uType = domain.UserBalanceHistoryTypeTask
		}

		if h.ReferralID.Valid {
			id = uint32(h.ReferralID.Int64)
			uType = domain.UserBalanceHistoryTypeReferral
		}

		_, err = tx.Exec(ctx, `insert into ts_user_balance_history(user_id, external_id, external_type, balance, currency_type, is_earned, reason) values ($1, $2, $3, $4, $5, $6, $7)`,
			h.UserID, id, uType, h.Points, domain.CurrencyTypePoints, true, h.Reason,
		)
		if err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}
