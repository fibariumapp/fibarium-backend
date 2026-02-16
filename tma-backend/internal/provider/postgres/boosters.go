package postgres

import (
	"context"
	"fmt"
	"time"

	"tma-backend/internal/domain"
	"tma-backend/internal/services/preload/boosters"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/pkg/errors"
)

func (r *Repo) GetBoosterByFilterNFT(ctx context.Context, req domain.BoosterNFT) (domain.Booster, error) {
	jsonb, err := json.Marshal(req)
	if err != nil {
		return domain.Booster{}, err
	}

	return r.fetchBoosterByFilter(ctx, jsonb)
}

func (r *Repo) fetchBoosterByFilter(ctx context.Context, search []byte) (domain.Booster, error) {
	const query = `select id, type, warmup_time, life_time, prop_data, booster_group from boosters where prop_data @> $1::jsonb and is_active = true limit 1`

	entity := domain.Booster{}
	err := r.db.QueryRow(ctx, query, search).Scan(
		&entity.ID, &entity.Type, &entity.WarmupTime, &entity.LifeTime, &entity.PropData, &entity.BoosterGroup,
	)
	switch {
	default:
		return entity, err
	case errors.Is(err, pgx.ErrNoRows):
		return entity, domain.ErrEntityNotFound
	case err == nil:
	}

	err = entity.UnmarshalJSON(entity.PropData)
	if err != nil {
		return entity, err
	}

	return entity, nil
}

func (r *Repo) CreateBoosters(ctx context.Context, items ...boosters.Booster) error {
	const query = `
		insert into boosters (name, is_active, type, prop_data, warmup_time, life_time, booster_group, priority_in_group) values ($1, $2, $3, $4, $5, $6, $7, $8)
		on conflict (type) do update set name = $1, is_active = $2, prop_data = $4, warmup_time = $5, life_time = $6, booster_group = $7, priority_in_group = $8, updated_at = now() at time zone 'utc'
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

	for i, item := range items {
		err = tx.QueryRow(ctx, query, item.Name, item.IsActive, item.Type, item.PropData, item.WarmupTime, item.LifeTime, item.BoosterGroup, item.PriorityInGroup).Scan(&items[i].ID)
		if err != nil {
			return err
		}
	}

	err = tx.Commit(ctx)
	if err != nil {
		return err
	}

	return nil
}

func (r *Repo) GetBoosterByID(ctx context.Context, id domain.BoosterID) (domain.Booster, error) {
	const query = `select id, type, name, warmup_time, life_time, prop_data, is_active, booster_group, priority_in_group from boosters where id = $1`

	entity := domain.Booster{}
	err := r.db.QueryRow(ctx, query, id).Scan(
		&entity.ID, &entity.Type, &entity.Name, &entity.WarmupTime,
		&entity.LifeTime, &entity.PropData, &entity.IsActive,
		&entity.BoosterGroup, &entity.PriorityInGroup,
	)
	switch {
	default:
		return entity, err
	case errors.Is(err, pgx.ErrNoRows):
		return entity, domain.ErrEntityNotFound
	case err == nil:
	}

	err = entity.UnmarshalJSON(entity.PropData)
	if err != nil {
		return entity, err
	}

	return entity, nil
}

func (r *Repo) UpdateUserBoosterWithTx(ctx context.Context, tx pgx.Tx, req domain.UpdateUserBoosterRequest) error {
	q := squirrel.Update("user_boosters").
		Set("updated_at", time.Now().UTC()).
		PlaceholderFormat(squirrel.Dollar)

	if req.Status > 0 {
		q = q.Set("status", uint32(req.Status))
	}

	if req.StartedAt != nil {
		q = q.Set("started_at", req.StartedAt)
	}

	if req.CompletedAt != nil {
		q = q.Set("completed_at", req.CompletedAt)
	}

	query, args, err := q.Where(squirrel.Eq{"id": req.ID}).ToSql()
	if err != nil {
		return fmt.Errorf("UpdateUserBoosterWithTx: %w", err)
	}

	_, err = tx.Exec(ctx, query, args...)
	return err
}
