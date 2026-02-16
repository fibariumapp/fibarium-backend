package postgres_indexer

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"tma-backend/internal/domain"
	"tma-backend/internal/services/preload/contracts"
)

func (r *Repo) GetContracts(ctx context.Context) ([]domain.Contract, error) {
	rows, err := r.db.Query(ctx, `select contract_address, name, description, prop_data, chain_id, status from contracts where status = $1`, domain.ContractStatusActive)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entities []domain.Contract
	for rows.Next() {
		var entity domain.Contract
		var propData sql.Null[[]byte]
		err = rows.Scan(&entity.Address, &entity.Name, &entity.Description, &propData, &entity.ChainID, &entity.Status)
		if err != nil {
			return nil, err
		}

		if propData.Valid {
			err = json.Unmarshal(propData.V, &entity.ContractPropData)
			if err != nil {
				return nil, fmt.Errorf("GetContracts: error unmarshalling contract prop_data: %w %s", err, entity.Address)
			}
		}

		entities = append(entities, entity)
	}

	err = rows.Err()
	if err != nil {
		return nil, err
	}

	return entities, nil
}

func (r *Repo) CreateContracts(ctx context.Context, items ...contracts.Contract) error {
	const query = `
		insert into contracts (contract_address, name, description, chain_id, status, prop_data) values ($1, $2, $3, $4, $5, $6)
		on conflict (chain_id, contract_address) do update set name = $2, description = $3, status = $5, prop_data = $6, updated_at = now() at time zone 'utc'
		returning id`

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
		_, err = tx.Exec(ctx, query, item.Address, item.Name, item.Description, item.ChainID, item.Status, item.PropData)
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
