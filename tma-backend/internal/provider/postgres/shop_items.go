package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"tma-backend/internal/domain"
	"tma-backend/internal/services/preload/shops"

	"github.com/Masterminds/squirrel"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (r *Repo) BuySpinsFromShop(ctx context.Context, tx pgx.Tx, userID domain.UserID, count domain.GameSpinsCount) error {
	var err error

	_, err = tx.Exec(ctx, `update tg_user_game_spins set spins = spins + $1, updated_at = now() at time zone 'utc' where user_id = $2`, count, userID)
	if err != nil {
		return fmt.Errorf("buySpinsFromShop: could not update telegram user game spins: %w", err)
	}

	return nil
}

func (r *Repo) CreateShopItemList(ctx context.Context, items ...shops.ShopItem) error {
	const query = `
		insert into shop_items (id, currency_id, name, price, status, category, payload, description, can_be_stacked) values ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		on conflict (id) do update set name = $3, price = $4, status = $5, category = $6, payload = $7, description = $8, can_be_stacked = $9, updated_at = now() at time zone 'utc'`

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
		currency, err := r.getCurrencyByType(ctx, domain.CurrencyType(d.CurrencyType))
		if err != nil {
			return err
		}

		_, err = tx.Exec(
			ctx, query, d.ID, currency.ID, d.Name, d.Price, d.Status, d.Category, d.Payload, d.Description, d.CanBeStacked,
		)
		if err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

func (r *Repo) GetShopItemList(ctx context.Context, req domain.GetShopItemListRequest) ([]domain.ShopItem, error) {
	q := squirrel.Select("si.id", "si.currency_id", "si.name", "si.description", "si.price", "si.status", "si.category", "si.payload", "si.total_items", "si.available_items", "si.deadline_at", "si.can_be_stacked", "c.name", "c.symbol").
		From("shop_items si").
		LeftJoin("currencies c on c.id = si.currency_id").
		Where(squirrel.Eq{"si.status": uint32(domain.ShopItemStatusActive)}).
		Where(squirrel.Eq{"c.is_active": true}).
		PlaceholderFormat(squirrel.Dollar)

	if req.Category > 0 {
		q = q.Where(squirrel.Eq{"si.category": uint32(req.Category)})
	}

	if req.CurrencyID != uuid.Nil {
		q = q.Where(squirrel.Eq{"si.currency_id": req.CurrencyID})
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

	var entities []domain.ShopItem
	for rows.Next() {
		var entity domain.ShopItem
		var deadlineAt sql.NullTime
		err = rows.Scan(
			&entity.ID, &entity.Currency.ID, &entity.Name, &entity.Description,
			&entity.Price, &entity.Status, &entity.Category,
			&entity.Payload,
			&entity.TotalItems, &entity.AvailableItems, &deadlineAt, &entity.CanBeStacked,
			&entity.Currency.Name, &entity.Currency.Symbol,
		)
		if err != nil {
			return nil, err
		}

		if deadlineAt.Valid {
			entity.DeadlineAt = &deadlineAt.Time
		}

		err = entity.UnmarshalJSON(entity.Payload)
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

func (r *Repo) GetShopItemByID(ctx context.Context, id domain.ShopItemID) (domain.ShopItem, error) {
	const query = `select si.id, si.currency_id, si.name, si.description, si.price, si.status, si.category, si.payload, si.status, si.total_items, si.available_items, si.deadline_at, si.can_be_stacked, c.name, c.symbol, c.type, c.active_for_payments, c.active_for_withdrawals from shop_items as si
	left join currencies c on c.id = si.currency_id where si.id = $1`

	var entity domain.ShopItem
	var deadlineAt sql.NullTime
	err := r.db.QueryRow(ctx, query, id).Scan(
		&entity.ID, &entity.Currency.ID, &entity.Name, &entity.Description,
		&entity.Price, &entity.Status, &entity.Category, &entity.Payload, &entity.Status,
		&entity.TotalItems, &entity.AvailableItems, &deadlineAt, &entity.CanBeStacked,
		&entity.Currency.Name, &entity.Currency.Symbol, &entity.Currency.Type,
		&entity.Currency.ActiveForPayments, &entity.Currency.ActiveForWithdrawals,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return entity, domain.ErrEntityNotFound
		}

		return entity, err
	}

	if deadlineAt.Valid {
		entity.DeadlineAt = &deadlineAt.Time
	}

	err = entity.UnmarshalJSON(entity.Payload)
	if err != nil {
		return entity, err
	}

	return entity, nil
}
