package postgres

import (
	"context"
	"database/sql"
	"errors"

	"tma-backend/internal/domain"
	"tma-backend/internal/services/preload/achievements"

	"github.com/jackc/pgx/v5"
)

func (r *Repo) CreateAchievementList(ctx context.Context, items ...achievements.Achievement) error {
	const query = `
		insert into achievements(name, logo_url, banner_url, description, prop_data, type, points, is_active) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		on conflict (type) do update set name = $1, logo_url = $2, banner_url = $3, description = $4, prop_data = $5, points = $7, is_active = $8
		returning id
	`

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback(ctx)
		}
	}()

	for i, d := range items {
		var id domain.AchievementID
		err = tx.QueryRow(
			ctx, query, d.Name, d.LogoURL, d.BannerURL, d.Description, d.PropData, d.Type, d.Points, d.IsActive,
		).Scan(&id)
		if err != nil {
			return err
		}
		items[i].ID = id
	}

	return tx.Commit(ctx)
}

func (r *Repo) GetAchievementByType(ctx context.Context, achType domain.AchievementType) (domain.Achievement, error) {
	const query = `select id, name, logo_url, banner_url, description, type, points, is_active from achievements where type = $1 and is_active = true limit 1`

	var entity domain.Achievement
	err := r.db.QueryRow(ctx, query, achType).Scan(
		&entity.ID, &entity.Name, &entity.LogoURL, &entity.BannerURL,
		&entity.Description, &entity.AchievementType, &entity.Points, &entity.IsActive,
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

type GetAchievementListRequest struct {
	IsClaimed *bool
	Count     int
}

func (r *Repo) GetAchievementUnclaimedList(ctx context.Context, userID domain.UserID, count int) ([]domain.Achievement, error) {
	const query = `
		select ua.is_claimed, ach.name, ach.points, ach.logo_url, ach.type from user_achievements as ua
		left join achievements as ach on ua.ach_id = ach.id
		where ua.user_id = $1 and ach.is_active = true
		order by ach.points limit $2`

	rows, err := r.db.Query(ctx, query, userID, count)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entities []domain.Achievement
	for rows.Next() {
		var entity domain.Achievement
		err = rows.Scan(&entity.IsClaimed, &entity.Name, &entity.Points, &entity.LogoURL, &entity.AchievementType)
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

func (r *Repo) CreateAchievementForUser(ctx context.Context, achievementID domain.AchievementID, userID domain.UserID, points domain.Points) error {
	_, err := r.db.Exec(ctx, `insert into user_achievements (user_id, ach_id, points) values ($1, $2, $3)`, userID, achievementID, points)
	return err
}

func (r *Repo) UpdateAchievementClaimed(ctx context.Context, userID domain.UserID, achID domain.AchievementID, points domain.Points) error {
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
			_ = tx.Rollback(ctx)
		}
	}()

	_, err = tx.Exec(ctx, updateTelegramUserPointsSQL, points, points, userID)
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, updateUserBalanceSQL, userID, currency.ID, points, points)
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, `insert into user_points_history(user_id, ach_id, points) values ($1, $2, $3)`,
		userID, achID, points,
	)

	_, err = tx.Exec(ctx, `insert into ts_user_balance_history(user_id, external_id, external_type, balance, currency_type, is_earned) values ($1, $2, $3, $4, $5, $6)`,
		userID, achID, domain.UserBalanceHistoryTypeAchievement, points, domain.CurrencyTypePoints, true,
	)

	_, err = tx.Exec(ctx, `update user_achievements set is_claimed = true, updated_at = now() at time zone 'utc' where user_id = $1 and ach_id = $2 and is_claimed = false`, userID, achID)
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *Repo) CheckUserAchievementStatus(ctx context.Context, userID domain.UserID, achID domain.AchievementID) (domain.UserAchievementStatus, error) {
	const query = `select is_claimed, points from user_achievements where user_id = $1 and ach_id = $2 limit 1`

	var isClaimed bool
	var points sql.Null[domain.Points]
	err := r.db.QueryRow(ctx, query, userID, achID).Scan(&isClaimed, &points)
	switch {
	default:
		return domain.UserAchievementStatus{}, err
	case errors.Is(err, pgx.ErrNoRows):
		return domain.UserAchievementStatus{}, nil
	case err == nil:
	}

	return domain.UserAchievementStatus{
		Exist:     true,
		IsClaimed: isClaimed,
		Points:    points.V,
	}, nil
}

func (r *Repo) GetAchievementListForUser(ctx context.Context, userID domain.UserID, count int) ([]domain.Achievement, error) {
	const query = `
		select ach.name, ach.description, ach.logo_url, ach.points, ach.type,
		case when ua.id is not null then true else false end as claimed
		from achievements as ach
		left join user_achievements as ua on ua.ach_id = ach.id and ua.user_id = $1 and ua.is_claimed = true
		order by ach.points limit $2
	`

	rows, err := r.db.Query(ctx, query, userID, count)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entities []domain.Achievement
	for rows.Next() {
		var entity domain.Achievement
		err = rows.Scan(
			&entity.Name, &entity.Description, &entity.LogoURL,
			&entity.Points, &entity.AchievementType, &entity.IsClaimed,
		)
		if err != nil {
			return nil, err
		}

		if entity.IsClaimed {
			entity.UserID = userID
		}

		entities = append(entities, entity)
	}

	err = rows.Err()
	if err != nil {
		return nil, err
	}

	return entities, nil
}
