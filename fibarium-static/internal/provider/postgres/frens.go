package postgres

import (
	"context"
	"errors"

	"web/internal/domain"

	"github.com/jackc/pgx/v5"
)

func (r *Repo) GetFrensNFT(ctx context.Context, index uint64) (domain.NftMetadata, error) {
	item := domain.NftMetadata{}
	err := r.db.QueryRow(ctx, `select name, description, attributes, image from fibarium_frens where index = $1 limit 1`, index).Scan(
		&item.Name, &item.Description, &item.Attributes, &item.Image)
	switch {
	default:
		return domain.NftMetadata{}, err
	case errors.Is(err, pgx.ErrNoRows):
		return domain.NftMetadata{}, domain.ErrEntityNotFound
	case err == nil:
	}

	return item, nil
}

func (r *Repo) GetFrensList(ctx context.Context) ([]domain.NftMetadata, error) {
	rows, err := r.db.Query(ctx, `select name, description, attributes, image, index from fibarium_frens`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entities []domain.NftMetadata
	for rows.Next() {
		var entity domain.NftMetadata
		err = rows.Scan(&entity.Name, &entity.Description, &entity.Attributes, &entity.Image, &entity.Index)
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
