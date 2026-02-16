package postgres

import (
	"context"
	"errors"

	"tma-backend/internal/domain"
	"tma-backend/internal/services/preload/nft_collections"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
)

func (r *Repo) GetFibariumFrens(ctx context.Context, req domain.GetFibariumFrensRequest) (domain.FibariumFrensNftItem, error) {
	q := squirrel.Select(
		"id", "nft_collection_id", "index", "address", "owner_address",
		"name", "description", "image", "rarity", "attributes", "is_active",
	).
		From("fibarium_frens").
		Limit(1).
		PlaceholderFormat(squirrel.Dollar)

	if req.Index > 0 {
		q = q.Where(squirrel.Eq{"index": uint32(req.Index)})
	}

	if req.OwnerAddress != "" {
		q = q.Where(squirrel.Eq{"owner_address": req.OwnerAddress})
	}

	if req.ItemAddress != "" {
		q = q.Where(squirrel.Eq{"address": req.ItemAddress})
	}

	var item domain.FibariumFrensNftItem
	query, args, err := q.ToSql()
	if err != nil {
		return item, err
	}

	err = r.db.QueryRow(ctx, query, args...).
		Scan(
			&item.ID, &item.NftCollectionID, &item.Index, &item.Address, &item.OwnerAddress,
			&item.Name, &item.Description, &item.Image, &item.Rarity, &item.Attributes, &item.IsActive,
		)
	switch {
	default:
		return domain.FibariumFrensNftItem{}, err
	case errors.Is(err, pgx.ErrNoRows):
		return domain.FibariumFrensNftItem{}, domain.ErrEntityNotFound
	case err == nil:
	}

	return item, nil
}

func (r *Repo) GetNftCollection(ctx context.Context, collection string) (domain.NftCollection, error) {
	var item domain.NftCollection
	err := r.db.QueryRow(ctx, `select id, address, metadata, chain_id, name, is_active from nft_collections where address = $1 and is_active = true limit 1`, collection).
		Scan(&item.ID, &item.Address, &item.Metadata, &item.ChainID, &item.Name, &item.IsActive)
	switch {
	default:
		return item, err
	case errors.Is(err, pgx.ErrNoRows):
		return item, domain.ErrEntityNotFound
	case err == nil:
	}

	return item, nil
}

func (r *Repo) CreateNftCollection(ctx context.Context, items ...nft_collections.Contract) error {
	const query = `
		insert into nft_collections (chain_id, address, name, is_active, metadata) values ($1, $2, $3, $4, $5)
		on conflict (chain_id, address) do update set name = $3, is_active = $4, metadata = $5`

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback(ctx)
		}
	}()

	for _, item := range items {
		_, err = tx.Exec(ctx, query, item.ChainID, item.Address, item.Name, item.IsActive, item.Metadata)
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

func (r *Repo) UpsertFibariumFrens(ctx context.Context, tx pgx.Tx, req domain.FibariumFrensNftItem) error {
	const query = `
	insert into fibarium_frens (nft_collection_id, index, address, owner_address, name, description, image, rarity, attributes, is_active, chain_id)
	values ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	on conflict (index) do update
	set owner_address = EXCLUDED.owner_address,
	updated_at = now() at time zone 'utc'`

	_, err := tx.Exec(ctx, query,
		req.NftCollectionID, req.Index, req.Address, req.OwnerAddress,
		req.Name, req.Description, req.Image, req.Rarity, req.Attributes, req.IsActive, req.ChainID,
	)

	return err
}

func (r *Repo) GetFibariumFrensList(ctx context.Context) ([]domain.FibariumFrensNftItem, error) {
	const query = `
		select id, nft_collection_id, index, address, owner_address, name, description, image, rarity, attributes, is_active 
		from fibarium_frens where is_active = true
	`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entities []domain.FibariumFrensNftItem
	for rows.Next() {
		var entity domain.FibariumFrensNftItem
		err = rows.Scan(
			&entity.ID, &entity.NftCollectionID, &entity.Index, &entity.Address, &entity.OwnerAddress,
			&entity.Name, &entity.Description, &entity.Image, &entity.Rarity, &entity.Attributes, &entity.IsActive,
		)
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
