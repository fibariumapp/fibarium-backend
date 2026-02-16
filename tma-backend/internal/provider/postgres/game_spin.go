package postgres

import (
	"context"
	"errors"
	"fmt"
	"sort"

	"tma-backend/internal/domain"
	"tma-backend/internal/services/preload/game_spins"
	"tma-backend/internal/services/preload/tasks"
	"tma-backend/internal/usecase/tgapp"

	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"
)

func (r *Repo) GetTelegramUserGameSpins(ctx context.Context, userID domain.UserID) (domain.GameSpinInfo, error) {
	var spin domain.GameSpinInfo
	err := r.db.QueryRow(ctx, `select spins, job_updated_at from tg_user_game_spins where user_id = $1 limit 1`, userID).
		Scan(&spin.GameSpinsCount, &spin.JobUpdatedAt)
	switch {
	default:
		return spin, fmt.Errorf("could not get telegram user game spins: %w", err)
	case errors.Is(err, pgx.ErrNoRows):
		return spin, domain.ErrEntityNotFound
	case err == nil:
	}

	return spin, nil
}

// GetGameSpinsList get spins from high probably to low (important for randomizer)
func (r *Repo) GetGameSpinsList(ctx context.Context) ([]domain.GameSpinItem, error) {
	rows, err := r.db.Query(ctx, `select id, title, points, increase, probability from tg_game_spins where is_active=true order by probability desc`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entities []domain.GameSpinItem
	for rows.Next() {
		entity := domain.GameSpinItem{}
		err = rows.Scan(&entity.ID, &entity.Title, &entity.Points, &entity.Increase, &entity.Probability)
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

func (r *Repo) GameSpinsUpdateForUser(ctx context.Context, userID domain.UserID, items ...tgapp.GameSpinUserUpdate) (domain.GameSpinsUpdateResponse, error) { //nolint:gocognit,gocyclo
	spinInfo, err := r.GetTelegramUserGameSpins(ctx, userID)
	if err != nil || spinInfo.GameSpinsCount == 0 {
		return domain.GameSpinsUpdateResponse{}, err
	}

	if int(spinInfo.GameSpinsCount) < len(items) {
		items = items[0:spinInfo.GameSpinsCount]
	}

	currency, err := r.getCurrencyByType(ctx, domain.CurrencyTypePoints)
	if err != nil {
		return domain.GameSpinsUpdateResponse{}, err
	}

	for i := range items {
		var points uint32
		var increase domain.GameSpinsCount
		err = r.db.QueryRow(ctx, `select points, increase from tg_game_spins where id = $1 limit 1`, items[i].ID).Scan(&points, &increase)
		switch {
		default:
			return domain.GameSpinsUpdateResponse{}, fmt.Errorf("could not get telegram user game spins from tg_game_spins: %w", err)
		case errors.Is(err, pgx.ErrNoRows):
			r.logger.Info("COULD NOT FIND GAME SPIN ITEM", zap.Uint32("ID", items[i].ID))
		case err == nil:
		}
		items[i].Points = points
		items[i].Increase = increase
	}

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return domain.GameSpinsUpdateResponse{}, err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback(ctx)
		}
	}()

	var points uint32
	for _, d := range items {
		if d.Increase == 0 && d.Points == 0 {
			continue
		}

		if d.Increase > 0 {
			spinInfo.GameSpinsCount += d.Increase
		} else {
			spinInfo.GameSpinsCount--
			points += d.Points
		}

		_, err = tx.Exec(ctx, `insert into tg_user_game_spins_history(user_id, points) values ($1, $2)`, userID, d.Points)
		if err != nil {
			return domain.GameSpinsUpdateResponse{}, fmt.Errorf("could not insert tg_user_game_spins_history: %w", err)
		}
	}

	_, err = tx.Exec(ctx, updateTelegramUserPointsSQL, points, points, userID)
	if err != nil {
		return domain.GameSpinsUpdateResponse{}, fmt.Errorf("could not update telegram user points: %w", err)
	}

	_, err = tx.Exec(ctx, updateUserBalanceSQL, userID, currency.ID, points, points)
	if err != nil {
		return domain.GameSpinsUpdateResponse{}, err
	}

	_, err = tx.Exec(ctx, `update tg_user_game_spins set spins = $1 where user_id = $2`, spinInfo.GameSpinsCount, userID)
	if err != nil {
		return domain.GameSpinsUpdateResponse{}, fmt.Errorf("could not update telegram user game spins: %w", err)
	}

	err = tx.Commit(ctx)
	if err != nil {
		return domain.GameSpinsUpdateResponse{}, fmt.Errorf("could commit tx: %w", err)
	}

	return domain.GameSpinsUpdateResponse{
		Spins:  spinInfo.GameSpinsCount,
		Points: domain.Points(points),
		Size:   len(items),
	}, nil
}

func (r *Repo) GameSpinsCreateForUser(ctx context.Context, userID domain.UserID, userSpinsCount domain.GameSpinsCount, item domain.GameSpinItem) (domain.GameSpinsCount, error) { //nolint:gocognit,gocyclo
	currency, err := r.getCurrencyByType(ctx, domain.CurrencyTypePoints)
	if err != nil {
		return 0, err
	}

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback(ctx)
		}
	}()

	var points domain.Points
	if item.Increase == 0 && item.Points == 0 {
		return 0, fmt.Errorf("invalid param item.Increase == 0 && item.Points == 0")
	}

	if item.Increase > 0 {
		userSpinsCount += item.Increase
	} else {
		userSpinsCount--
		points += item.Points
	}

	_, err = tx.Exec(ctx, `insert into tg_user_game_spins_history(user_id, points) values ($1, $2)`, userID, points)
	if err != nil {
		return 0, fmt.Errorf("could not insert tg_user_game_spins_history: %w", err)
	}

	_, err = tx.Exec(ctx, updateTelegramUserPointsSQL, points, points, userID)
	if err != nil {
		return 0, fmt.Errorf("could not update telegram user points: %w", err)
	}

	_, err = tx.Exec(ctx, updateUserBalanceSQL, userID, currency.ID, points, points)
	if err != nil {
		return 0, err
	}

	_, err = tx.Exec(ctx, `update tg_user_game_spins set spins = $1, updated_at = now() at time zone 'utc' where user_id = $2`, userSpinsCount, userID)
	if err != nil {
		return 0, fmt.Errorf("could not update telegram user game spins: %w", err)
	}

	err = tx.Commit(ctx)
	if err != nil {
		return 0, fmt.Errorf("could commit tx: %w", err)
	}

	return userSpinsCount, nil
}

func (r *Repo) CreateGameSpinList(ctx context.Context, items ...game_spins.GameSpin) error {
	const query = `
		insert into tg_game_spins(title, points, increase, is_active, probability) VALUES ($1, $2, $3, $4, $5)
		on conflict (title) do update set points = $2, increase = $3, is_active = $4, probability = $5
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

	for _, d := range items {
		_, err = tx.Exec(
			ctx, query, d.Title, d.Points, d.Increase, d.IsActive, d.Probability,
		)
		if err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

func (r *Repo) CreateTaskList(ctx context.Context, items ...tasks.Task) error {
	const query = `
		insert into properties(external_id, name, logo_urls, category, type, points, priority, prop_data, is_active, is_one_time, is_web, is_tma, short_info, prop_id, description) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
		on conflict (name) do update set logo_urls = $3, category = $4, type = $5, points = $6, priority = $7, prop_data = $8, is_active = $9, is_one_time = $10, is_web = $11, is_tma = $12, short_info = $13, prop_id = $14, description = $15
	`

	sort.Slice(items, func(i, j int) bool {
		if items[i].ParentTaskType == nil && items[j].ParentTaskType != nil {
			return true
		}

		if items[i].ParentTaskType != nil && items[j].ParentTaskType == nil {
			return false
		}

		if items[i].ParentTaskType == nil && items[j].ParentTaskType == nil {
			return false
		}

		return *items[i].ParentTaskType < *items[j].ParentTaskType
	})

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback(ctx)
		}
	}()

	for _, d := range items {
		var parentTaskID *uint32
		if d.ParentTaskType != nil {
			err = tx.QueryRow(ctx, `select id from properties where type = $1 order by id limit 1`, *d.ParentTaskType).Scan(&parentTaskID)
			if err != nil {
				return err
			}
		}
		_, err = tx.Exec(
			ctx, query, d.ExternalID, d.Name, d.LogoURLs,
			d.Category, d.Type, d.Points, d.Priority, d.PropData,
			d.IsActive, d.IsOneTime, d.IsWeb, d.IsTMA, d.ShortInfo, parentTaskID, d.Description,
		)
		if err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}
