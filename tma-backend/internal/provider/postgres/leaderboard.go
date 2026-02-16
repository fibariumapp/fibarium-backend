package postgres

import (
	"context"
	"errors"
	"fmt"

	"tma-backend/internal/domain"

	"github.com/jackc/pgx/v5"
)

func (r *Repo) GetTgUserRank(ctx context.Context, id domain.UserID) (domain.UserRank, error) {
	const query = `
		SELECT id, total_points, rank FROM (SELECT id, total_points, RANK() OVER (ORDER BY total_points DESC) AS rank FROM users) AS ranked_users WHERE id = $1`

	var entity domain.UserRank
	err := r.db.QueryRow(ctx, query, id).Scan(&entity.ID, &entity.TotalPoints, &entity.Rank)
	switch {
	default:
		return entity, fmt.Errorf("couldn't get user rank by id from repo %w", err)
	case errors.Is(err, pgx.ErrNoRows):
		return entity, domain.ErrEntityNotFound
	case err == nil:
	}

	return entity, nil
}

func (r *Repo) GetTgLeaderboard(ctx context.Context, count int) ([]domain.LeaderboardUser, error) {
	const query = `select id, total_points, username, first_name from users order by total_points desc limit $1`

	rows, err := r.db.Query(ctx, query, count)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entities []domain.LeaderboardUser
	for rows.Next() {
		var entity domain.LeaderboardUser
		var firstName string
		err = rows.Scan(&entity.ID, &entity.TotalPoints, &entity.Username, &firstName)
		if err != nil {
			return nil, err
		}

		if entity.Username == "" {
			entity.Username = firstName
		}

		entities = append(entities, entity)
	}

	err = rows.Err()
	if err != nil {
		return nil, err
	}

	return entities, nil
}
