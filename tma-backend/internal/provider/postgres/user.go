package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"tma-backend/internal/domain"
	"tma-backend/pkg/constants"
	"tma-backend/pkg/utils"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/lib/pq"
	"github.com/pkg/errors"
	"go.uber.org/zap"
)

const (
	updateTelegramUserPointsSQL = `update users set balance_points = balance_points + $1, total_points = total_points + $2, updated_at = now() at time zone 'utc' where id = $3`

	updateUserBalanceSQL = `
		INSERT INTO user_balances (user_id, currency_id, balance, total_balance)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (user_id, currency_id) 
		DO UPDATE SET
			balance = user_balances.balance + EXCLUDED.balance,
			total_balance = user_balances.total_balance + EXCLUDED.total_balance,
			updated_at = now() at time zone 'utc'`
)

func (r *Repo) CreateReferralTelegramUser(ctx context.Context, invited domain.UserID, items []domain.InvitedByUser) error {
	if len(items) == 0 {
		return nil
	}

	if len(items) > constants.MaxReferralsDepth {
		items = items[:constants.MaxReferralsDepth]
	}

	currency, err := r.getCurrencyByType(ctx, domain.CurrencyTypePoints)
	if err != nil {
		return err
	}

	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			r.logger.Info("CreateReferralTelegramUser: Rollback transaction with reason", zap.Error(err))
			_ = tx.Rollback(ctx)
		}
	}()

	columns := []string{"invited_user_id"}
	fields := []string{"$1"}
	args := []any{invited}
	for i, item := range items {
		columns = append(columns, fmt.Sprintf("inviter_level_%d_id", i+1))
		fields = append(fields, fmt.Sprintf("$%d", i+2))
		args = append(args, item.ID)
	}
	query := fmt.Sprintf(`insert into referral_users (%s) values (%s) returning id`, strings.Join(columns, ","), strings.Join(fields, ","))

	var referralID uint32
	err = tx.QueryRow(ctx, query, args...).Scan(&referralID)
	if err != nil {
		return err
	}

	for _, item := range items {
		if item.UserStatus != domain.UserStatusActive {
			continue
		}

		_, err = tx.Exec(ctx, updateUserBalanceSQL, item.ID, currency.ID, item.InviteBonus, item.InviteBonus)
		if err != nil {
			return err
		}

		_, err = tx.Exec(ctx, updateTelegramUserPointsSQL, item.InviteBonus, item.InviteBonus, item.ID)
		if err != nil {
			return err
		}

		_, err = tx.Exec(ctx, `insert into user_points_history(user_id, referral_id, points) values ($1, $2, $3)`, item.ID, referralID, item.InviteBonus)
		if err != nil {
			return err
		}

		_, err = tx.Exec(ctx, `insert into ts_user_balance_history(user_id, external_id, external_type, balance, currency_type, is_earned) values ($1, $2, $3, $4, $5, $6)`,
			item.ID, referralID, domain.UserBalanceHistoryTypeReferral, item.InviteBonus, domain.CurrencyTypePoints, true,
		)
		if err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

func (r *Repo) CreateTelegramUser(ctx context.Context, req domain.CreateTelegramUserRequest) (domain.UserID, error) {
	currency, err := r.getCurrencyByType(ctx, domain.CurrencyTypePoints)
	if err != nil {
		return 0, err
	}

	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return 0, err
	}
	defer func() {
		if err != nil {
			r.logger.Info("CreateTelegramUser: Rollback transaction with reason", zap.Error(err))
			_ = tx.Rollback(ctx)
		}
	}()

	// step 1 - create telegram user
	var userID uint64
	const createTelegramUserQuery = `
		insert into users (external_id, username, first_name, profile_img, language_code, telegram_id, is_tg_premium, is_tma, referral_code, status)
		values ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	returning id`
	err = tx.QueryRow(
		ctx, createTelegramUserQuery,
		utils.NewID(), req.UserName, req.FirstName, req.PhotoURL, req.UserLanguage, req.TelegramID, req.IsPremium, req.IsTMA, req.ReferralCode, domain.UserStatusActive,
	).Scan(&userID)
	if err != nil {
		if isDuplicateKeyValue(err) {
			return 0, domain.ErrEntityDuplicate
		}
		return 0, err
	}

	// step 2 - create telegram game spins for user
	const createTelegramGameSpinsQuery = `insert into tg_user_game_spins (user_id, spins) values ($1, $2)`
	_, err = tx.Exec(ctx, createTelegramGameSpinsQuery, userID, constants.DefaultGameSpinsDailyCount)
	switch {
	default:
		return 0, err
	case isDuplicateKeyValue(err):
	case err == nil:
	}

	// step 3 - add bonuses gm, premium, welcome
	if req.IsTMA {
		for _, gift := range req.Gifts {
			if gift.IsOneTime {
				_, err = tx.Exec(ctx, `insert into user_properties (user_id, prop_id, is_claimed) values ($1, $2, true)`, userID, gift.ID)
				if err != nil {
					if isDuplicateKeyValue(err) {
						continue
					}
					return 0, err
				}

				_, err = tx.Exec(ctx, `insert into user_points_history(user_id, prop_id, points) values ($1, $2, $3)`,
					userID, gift.ID, gift.Points,
				)

				_, err = tx.Exec(ctx, `insert into ts_user_balance_history(user_id, external_id, external_type, balance, currency_type, is_earned) values ($1, $2, $3, $4, $5, $6)`,
					userID, gift.ID, domain.UserBalanceHistoryTypeTask, gift.Points, domain.CurrencyTypePoints, true,
				)
			} else {
				_, err = tx.Exec(ctx, `insert into user_properties_daily_tasks (user_id, prop_id, next_bonus_after) values ($1, $2, $3)`, userID, gift.ID, time.Now().UTC().Add(24*time.Hour).Truncate(24*time.Hour)) //nolint:mnd
				if err != nil {
					return 0, err
				}

				_, err = tx.Exec(ctx, `insert into user_points_history(user_id, prop_daily_id, points) values ($1, $2, $3)`,
					userID, gift.ID, gift.Points,
				)

				_, err = tx.Exec(ctx, `insert into ts_user_balance_history(user_id, external_id, external_type, balance, currency_type, is_earned) values ($1, $2, $3, $4, $5, $6)`,
					userID, gift.ID, domain.UserBalanceHistoryTypeDailyTask, gift.Points, domain.CurrencyTypePoints, true,
				)
			}

			_, err = tx.Exec(ctx, updateUserBalanceSQL, userID, currency.ID, gift.Points, gift.Points)
			if err != nil {
				return 0, err
			}

			_, err = tx.Exec(ctx, updateTelegramUserPointsSQL, gift.Points, gift.Points, userID)
			if err != nil {
				return 0, err
			}
		}
	}

	err = tx.Commit(ctx)
	if err != nil {
		return 0, err
	}

	return domain.UserID(userID), nil
}

func (r *Repo) GetTelegramUserByID(ctx context.Context, userID domain.UserID) (domain.TelegramUser, error) {
	var entity domain.TelegramUser
	var invitedBy sql.Null[uint32]

	var userPrivilegesID sql.Null[uint32]
	var userPrivilegesPointerBoost sql.Null[uint32]
	var userPrivilegesMinWithdrawalUSD sql.Null[uint32]
	var userPrivilegesHasWithdrawalPriority sql.NullBool
	var userPrivilegesMaxTonWallets sql.Null[uint32]

	err := r.db.QueryRow(ctx, `
		select tu.id, tu.username, tu.first_name, tu.language_code, tu.status,
			tu.balance_points, tu.total_points, tu.is_web, tu.is_tma,
			tu.profile_img, tu.telegram_id, tu.referral_code, ru.inviter_level_1_id,
			up.id, up.pointer_boost, up.min_withdrawal_usd, up.has_withdrawal_priority, up.max_ton_wallets
		from users as tu
		left join referral_users ru on tu.id = ru.invited_user_id
		left join user_privileges up on tu.id = up.user_id
		where tu.id = $1 limit 1`, userID).Scan(
		&entity.ID, &entity.UserName, &entity.FirstName,
		&entity.UserLanguage, &entity.Status,
		&entity.BalancePoints, &entity.TotalPoints,
		&entity.IsWeb, &entity.IsTMA, &entity.ProfileURL,
		&entity.TelegramID, &entity.ReferralCode, &invitedBy,
		&userPrivilegesID, &userPrivilegesPointerBoost,
		&userPrivilegesMinWithdrawalUSD, &userPrivilegesHasWithdrawalPriority,
		&userPrivilegesMaxTonWallets,
	)
	switch {
	default:
		return entity, err
	case errors.Is(err, pgx.ErrNoRows):
		return entity, domain.ErrEntityNotFound
	case err == nil:
	}

	if invitedBy.Valid {
		v := domain.UserID(invitedBy.V)
		entity.InvitedBy = &v
	}

	if userPrivilegesID.Valid {
		entity.UserPrivilege = &domain.UserPrivilege{
			ID:                    userPrivilegesID.V,
			UserID:                userID,
			PointerBoost:          userPrivilegesPointerBoost.V,
			MinWithdrawalUSD:      userPrivilegesMinWithdrawalUSD.V,
			HasWithdrawalPriority: userPrivilegesHasWithdrawalPriority.Bool,
			MaxTonWallets:         userPrivilegesMaxTonWallets.V,
		}
	}

	return entity, nil
}

func (r *Repo) GetTelegramUserByTelegramID(ctx context.Context, telegramID domain.TelegramID) (domain.TelegramUser, error) {
	var entity domain.TelegramUser
	err := r.db.QueryRow(ctx, `select id, balance_points, referral_code, status from users where telegram_id = $1 limit 1`, telegramID).Scan(
		&entity.ID, &entity.BalancePoints, &entity.ReferralCode, &entity.Status,
	)
	switch {
	default:
		return entity, err
	case errors.Is(err, pgx.ErrNoRows):
		return entity, domain.ErrEntityNotFound
	case err == nil:
	}

	return entity, nil
}

func (r *Repo) GetTelegramUserByReferralID(ctx context.Context, referralID string) (domain.TelegramUser, error) {
	var entity domain.TelegramUser
	var invitedBy sql.Null[uint32]
	err := r.db.QueryRow(ctx, `
		select u.id, u.telegram_id, u.status, ru.inviter_level_1_id from users as u
		left join referral_users as ru on ru.invited_user_id = u.id 
		where u.referral_code=$1 limit 1`, referralID,
	).Scan(&entity.ID, &entity.TelegramID, &entity.Status, &invitedBy)
	switch {
	default:
		return entity, err
	case errors.Is(err, pgx.ErrNoRows):
		return entity, domain.ErrEntityNotFound
	case err == nil:
	}

	if invitedBy.Valid {
		v := domain.UserID(invitedBy.V)
		entity.InvitedBy = &v
	}

	return entity, nil
}

func (r *Repo) UpdateUserInfo(ctx context.Context, req domain.UpdateUserInfoRequest) error {
	var needUpdate bool
	q := squirrel.Update("users").PlaceholderFormat(squirrel.Dollar)
	if req.ProfileURL != nil {
		needUpdate = true
		q = q.Set("profile_img", *req.ProfileURL)
	}

	if req.IsTMA != nil {
		needUpdate = true
		q = q.Set("is_tma", *req.IsTMA)
	}

	if req.Username != nil {
		needUpdate = true
		q = q.Set("username", *req.Username)
	}

	if req.FirstName != nil {
		needUpdate = true
		q = q.Set("first_name", *req.FirstName)
	}

	if req.UserStatus > 0 {
		needUpdate = true
		q = q.Set("status", req.UserStatus)
	}

	if needUpdate == false {
		return nil
	}

	q = q.Set("updated_at", time.Now().UTC())

	var whereSolution squirrel.Eq
	if req.UserID > 0 {
		whereSolution = squirrel.Eq{"id": req.UserID}
	} else if req.TelegramID > 0 {
		whereSolution = squirrel.Eq{"telegram_id": req.TelegramID}
	} else {
		r.logger.Info("update user ID parameter not defined", zap.Any("req", req))
		return nil
	}

	query, args, err := q.Where(whereSolution).ToSql()
	if err != nil {
		return fmt.Errorf("update user info: %w", err)
	}

	_, err = r.db.Exec(ctx, query, args...)
	return err
}

func (r *Repo) GetUsersForSpinsUpdate(ctx context.Context, currentTime time.Time) ([]domain.UserID, error) {
	const query = "select user_id from tg_user_game_spins where spins < 8 and  $1 - updated_at < INTERVAL '24 hours'"

	rows, err := r.db.Query(ctx, query, currentTime)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entities []domain.UserID
	for rows.Next() {
		var entity domain.UserID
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

func (r *Repo) UpdateUserGameSpins(ctx context.Context, currentTime time.Time) error {
	const query = `
		update tg_user_game_spins set spins = 8, job_updated_at = now() at time zone 'UTC'
		where spins < 8 and $1::timestamptz - job_updated_at > INTERVAL '24 hours'
	`

	_, err := r.db.Exec(ctx, query, currentTime)
	return err
}

func (r *Repo) GetCountReferrals(ctx context.Context, userID domain.UserID) (uint32, error) {
	var count uint32
	err := r.db.QueryRow(ctx, `select count(*) from referral_users where inviter_level_1_id = $1`, userID).Scan(&count)
	return count, err
}

func (r *Repo) GetUserPreviewFromGuild(ctx context.Context, ids []domain.TelegramID, count uint32) ([]string, error) {
	rows, err := r.db.Query(ctx,
		`select profile_img from users where telegram_id = any($1) order by id desc limit $2`, ids, count,
	)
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

func (r *Repo) UpdateUserPoints(ctx context.Context, req domain.UpdateUserBalanceRequest) error {
	currency, err := r.getCurrencyByType(ctx, req.CurrencyType)
	if err != nil {
		return fmt.Errorf("UpdateUserPoints: get currency type %w %s", err, req.CurrencyType)
	}

	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return fmt.Errorf("repo.UpdateUserPoints: begin tx: %w", err)
	}
	defer func() {
		if err != nil {
			r.logger.Info("UpdateUserPoints: Rollback transaction with reason", zap.Error(err))
			_ = tx.Rollback(ctx)
		}
	}()

	if req.CurrencyType == domain.CurrencyTypePoints {
		const query = `update users set balance_points = balance_points + $1, total_points = total_points + $2, updated_at = now() at time zone 'utc' where id = $3`
		_, err = tx.Exec(ctx, query, req.Balance, req.Balance, req.UserID)
		if err != nil {
			return fmt.Errorf("repo.UpdateUserPoints: update user points: %w", err)
		}
	}

	_, err = tx.Exec(ctx, updateUserBalanceSQL, req.UserID, currency.ID, req.Balance, req.Balance)
	if err != nil {
		return fmt.Errorf("repo.UpdateUserPoints: update user balance points: %w", err)
	}

	_, err = tx.Exec(ctx, `insert into ts_user_balance_history(user_id, external_id, external_type, balance, currency_type, is_earned) values ($1, $2, $3, $4, $5, $6)`,
		req.UserID, req.ExternalID, req.ExternalType, req.Balance, req.CurrencyType, true,
	)
	if err != nil {
		return fmt.Errorf("repo.UpdateUserPoints: insert user history: %w", err)
	}

	return tx.Commit(ctx)
}

func (r *Repo) CreateReferralRewards(ctx context.Context, invitedID domain.UserID, items []domain.InvitedByUser) error {
	if len(items) == 0 {
		return nil
	}

	if len(items) > constants.MaxReferralsDepth {
		items = items[:constants.MaxReferralsDepth]
	}

	for _, item := range items {
		_, err := r.getCurrencyByType(ctx, item.CurrencyType) // preload cache for currencies
		if err != nil {
			return fmt.Errorf("repo.CreateReferralRewards: get currency type: %w %+v", err, item.CurrencyType)
		}
	}

	var referralID uint32
	err := r.db.QueryRow(ctx, `select id from referral_users where invited_user_id = $1 limit 1`, invitedID).Scan(&referralID)
	if err != nil {
		return fmt.Errorf("repo.CreateReferralRewards: select referralID %w", err)
	}

	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return fmt.Errorf("repo.CreateReferralRewards: begin tx: %w", err)
	}
	defer func() {
		if err != nil {
			r.logger.Info("CreateReferralRewards: Rollback transaction with reason", zap.Error(err))
			_ = tx.Rollback(ctx)
		}
	}()

	for _, item := range items {
		if item.UserStatus != domain.UserStatusActive {
			continue
		}

		currency, err := r.getCurrencyByType(ctx, item.CurrencyType)
		if err != nil {
			return err
		}

		_, err = tx.Exec(ctx, updateTelegramUserPointsSQL, item.InviteBonus, item.InviteBonus, item.ID)
		if err != nil {
			return err
		}

		_, err = tx.Exec(ctx, updateUserBalanceSQL, item.ID, currency.ID, item.InviteBonus, item.InviteBonus)
		if err != nil {
			return err
		}

		_, err = tx.Exec(ctx, `insert into user_points_history(user_id, referral_id, points) values ($1, $2, $3)`, item.ID, referralID, item.InviteBonus)
		if err != nil {
			return err
		}

		_, err = tx.Exec(ctx, `insert into ts_user_balance_history(user_id, external_id, external_type, balance, currency_type, is_earned) values ($1, $2, $3, $4, $5, $6)`,
			item.ID, referralID, domain.UserBalanceHistoryTypeReferral, item.InviteBonus, item.CurrencyType, true,
		)
	}

	return tx.Commit(ctx)
}

func (r *Repo) CreateUserBooster(ctx context.Context, req domain.CreateUserBoosterRequest) error {
	const query = `insert into user_boosters (user_id, booster_id, started_at, completed_at, status) values ($1, $2, $3, $4, $5)`
	_, err := r.db.Exec(ctx, query, req.UserID, req.BoosterID, req.StartedAt, req.CompletedAt, req.Status)
	return err
}

func (r *Repo) CreateUserBoosterWithTx(ctx context.Context, tx pgx.Tx, req domain.CreateUserBoosterRequest) error {
	const query = `insert into user_boosters (user_id, booster_id, started_at, completed_at, status) values ($1, $2, $3, $4, $5)`
	_, err := tx.Exec(ctx, query, req.UserID, req.BoosterID, req.StartedAt, req.CompletedAt, req.Status)
	return err
}

func (r *Repo) UpsertUserPrivilegesWithTx(ctx context.Context, tx pgx.Tx, req domain.CreateUserPrivilegesRequest) error {
	const query = `
	insert into user_privileges (user_id, pointer_boost, min_withdrawal_usd, has_withdrawal_priority, max_ton_wallets)
	values ($1, $2, $3, $4, $5)
	on conflict (user_id) do update
	set pointer_boost = EXCLUDED.pointer_boost,
	min_withdrawal_usd = EXCLUDED.min_withdrawal_usd,
	has_withdrawal_priority = EXCLUDED.has_withdrawal_priority,
	updated_at = now() at time zone 'utc'`

	_, err := tx.Exec(ctx, query, req.UserID, req.PointerBoost, req.MinWithdrawalUsd, req.HasWithdrawalPriority, req.MaxTonWallets)
	return err
}

func (r *Repo) GetUserPrivilegesByUserID(ctx context.Context, userID domain.UserID) (domain.UserPrivilege, error) {
	const query = `select id, user_id, pointer_boost, min_withdrawal_usd, has_withdrawal_priority, max_ton_wallets from user_privileges where user_id = $1`

	var entity domain.UserPrivilege
	err := r.db.QueryRow(ctx, query, userID).Scan(&entity.ID, &entity.UserID, &entity.PointerBoost, &entity.MinWithdrawalUSD, &entity.HasWithdrawalPriority, &entity.MaxTonWallets)
	switch {
	default:
		return entity, err
	case errors.Is(err, pgx.ErrNoRows):
		return entity, domain.ErrEntityNotFound
	case err == nil:
	}

	return entity, nil
}

func (r *Repo) GetUserBoosters(ctx context.Context, req domain.GetUserBoostersRequest) ([]domain.UserBooster, error) {
	q := squirrel.Select("id", "user_id", "booster_id", "started_at", "completed_at", "status").
		From("user_boosters").
		OrderBy("id").
		PlaceholderFormat(squirrel.Dollar)

	if len(req.Statuses) > 0 {
		q = q.Where("status = any(?)", pq.Array(req.Statuses))
	}

	if req.UserID > 0 {
		q = q.Where("user_id = ?", uint32(req.UserID))
	}

	if req.WithStarted {
		q = q.Where("started_at < ?", req.CurrentTime)
		q = q.Where("started_at is not null")
	} else if req.WithCompleted {
		q = q.Where("completed_at < ?", req.CurrentTime)
		q = q.Where("completed_at is not null")
	}

	query, args, err := q.ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entities []domain.UserBooster
	for rows.Next() {
		var entity domain.UserBooster
		err = rows.Scan(&entity.ID, &entity.UserID, &entity.BoosterID, &entity.StartedAt, &entity.CompletedAt, &entity.Status)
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

func (r *Repo) GetUserBooster(ctx context.Context, userID domain.UserID, boosterID domain.BoosterID) (domain.UserBooster, error) {
	const query = `select id, user_id, booster_id, started_at, completed_at, status from user_boosters where user_id = $1 and booster_id = $2 order by id desc limit 1`

	entity := domain.UserBooster{}
	err := r.db.QueryRow(ctx, query, userID, boosterID).Scan(
		&entity.ID, &entity.UserID, &entity.BoosterID, &entity.StartedAt, &entity.CompletedAt, &entity.Status,
	)
	switch {
	default:
		return entity, err
	case errors.Is(err, pgx.ErrNoRows):
		return entity, domain.ErrEntityNotFound
	case err == nil:
	}

	return entity, nil
}
