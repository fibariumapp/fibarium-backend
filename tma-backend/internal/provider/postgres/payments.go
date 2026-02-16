package postgres

import (
	"context"
	"database/sql"
	"errors"

	"tma-backend/internal/domain"
	"tma-backend/internal/services/preload/currencies"

	"github.com/Masterminds/squirrel"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"
)

func (r *Repo) CreateCurrencies(ctx context.Context, items ...currencies.Currency) error {
	const query = `
		insert into currencies (name, symbol, type, active_for_payments, active_for_withdrawals, price_usd, chain_id) values ($1, $2, $3, $4, $5, $6, $7)
		on conflict (symbol, chain_id) do update set symbol = $2, type = $3, active_for_payments = $4, active_for_withdrawals = $5, price_usd = $6, updated_at = now() at time zone 'utc'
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

	for i, d := range items {
		var id uuid.UUID
		err = tx.QueryRow(ctx, query, d.Name, d.Symbol, d.Type, d.ActiveForPayments, d.ActiveForWithdrawals, d.PriceUSD, d.ChainID).Scan(&id)
		if err != nil {
			return err
		}
		items[i].ID = id
	}

	err = tx.Commit(ctx)
	if err != nil {
		return err
	}

	for _, d := range items {
		_, err := r.getCurrencyByType(ctx, domain.CurrencyType(d.Type)) // hot cache for future
		if err != nil {
			return err
		}
	}

	return nil
}

func (r *Repo) GetCurrencyByType(ctx context.Context, currencyType domain.CurrencyType) (domain.Currency, error) {
	const query = `select id, name, symbol, type, active_for_payments, active_for_withdrawals from currencies where type = $1 limit 1`

	var entity domain.Currency
	err := r.db.QueryRow(ctx, query, currencyType).Scan(
		&entity.ID, &entity.Name, &entity.Symbol, &entity.Type, &entity.ActiveForPayments, &entity.ActiveForWithdrawals,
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

func (r *Repo) GetCurrencyList(ctx context.Context, req domain.GetCurrencyListRequest) ([]domain.Currency, error) {
	q := squirrel.Select("id, name, symbol, type, active_for_payments, active_for_withdrawals").
		From("currencies").
		PlaceholderFormat(squirrel.Dollar)

	if req.ActiveForPayments {
		q = q.Where(squirrel.Eq{"active_for_payments": true})
	}

	if req.ActiveForWithdrawals {
		q = q.Where(squirrel.Eq{"active_for_withdrawals": true})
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

	var entities []domain.Currency
	for rows.Next() {
		var entity domain.Currency
		err = rows.Scan(&entity.ID, &entity.Name, &entity.Symbol, &entity.Type, &entity.ActiveForPayments, &entity.ActiveForWithdrawals)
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

func (r *Repo) CreatePaymentInvoice(ctx context.Context, req domain.CreatePaymentInvoiceRequest) error {
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			r.logger.Info("CreatePaymentInvoice: Rollback transaction with reason", zap.Error(err))
			_ = tx.Rollback(ctx)
		}
	}()

	const query = `insert into payments (shop_item_id, currency_id, user_id, price, status, payment_link, payment_method) VALUES ($1, $2, $3, $4, $5, $6, $7)`
	_, err = tx.Exec(ctx, query, req.ShopItemID, req.CurrencyID, req.UserID, req.Price, domain.PaymentStatusPending, req.PaymentLink, req.PaymentMethod)
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *Repo) GetPaymentStatusByID(ctx context.Context, id domain.PaymentID) (domain.PaymentStatusResponse, error) {
	const query = `select p.status, si.status from payments as p left join shop_items si on p.shop_item_id = si.id where p.id = $1`

	entity := domain.PaymentStatusResponse{PaymentID: id}
	err := r.db.QueryRow(ctx, query, id).Scan(&entity.PaymentStatus, &entity.ShopItemStatus)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return entity, domain.ErrEntityNotFound
		}

		return entity, err
	}

	return entity, nil
}

func (r *Repo) GetPaymentByID(ctx context.Context, id domain.PaymentID) (domain.Payment, error) {
	const query = `
		select p.price, p.status, p.user_id, si.id, si.category, si.payload, si.status, si.total_items, si.available_items, si.deadline_at, si.can_be_stacked, c.name, c.symbol, c.type, c.active_for_payments, c.active_for_withdrawals
	 	from payments as p
		left join shop_items si on si.id = p.shop_item_id
		left join currencies c on c.id = p.currency_id
		where p.id = $1
	`

	entity := domain.Payment{ID: id}
	var deadlineAt sql.NullTime
	err := r.db.QueryRow(ctx, query, id).Scan(
		&entity.Price, &entity.Status, &entity.UserID,
		&entity.ShopItem.ID, &entity.ShopItem.Category, &entity.ShopItem.Payload, &entity.ShopItem.Status,
		&entity.ShopItem.TotalItems, &entity.ShopItem.AvailableItems, &deadlineAt, &entity.ShopItem.CanBeStacked,
		&entity.Currency.Name, &entity.Currency.Symbol, &entity.Currency.Type, &entity.Currency.ActiveForPayments, &entity.Currency.ActiveForWithdrawals,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return entity, domain.ErrEntityNotFound
		}

		return entity, err
	}

	if deadlineAt.Valid {
		entity.ShopItem.DeadlineAt = &deadlineAt.Time
	}

	err = entity.ShopItem.UnmarshalJSON(entity.ShopItem.Payload)
	if err != nil {
		return entity, err
	}

	return entity, nil
}

func (r *Repo) CreatePaymentSuccessful(ctx context.Context, tx pgx.Tx, req domain.CreatePaymentSuccessfulRequest) error {
	const query = `
		update payments set status = $1, external_payment_id = $2, updated_at = now() at time zone 'UTC'
		where id = $3
	`

	_, err := tx.Exec(ctx, query, domain.PaymentStatusCompleted, req.ExternalProviderID, req.ID)
	return err
}

func (r *Repo) CreateUserProduct(ctx context.Context, tx pgx.Tx, req domain.CreateUserProductRequest) error {
	const query = `insert into user_products (user_id, shop_item_id, is_active, deadline_at) values ($1, $2, $3, $4)`
	_, err := tx.Exec(ctx, query, req.UserID, req.ShopItemID, true, req.Deadline)
	return err
}

func (r *Repo) GetUserProduct(ctx context.Context, userID domain.UserID, shopItemID domain.ShopItemID) (domain.UserProduct, error) {
	const query = `
		select is_active, deadline_at
	 	from user_products
		where user_id = $1 and shop_item_id = $2`

	var deadlineAt sql.NullTime
	entity := domain.UserProduct{UserID: userID, ShopItemID: shopItemID}
	err := r.db.QueryRow(ctx, query, userID, shopItemID).Scan(
		&entity.IsActive, &deadlineAt,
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

	return entity, nil
}

func (r *Repo) UpdateUserProduct(ctx context.Context, req domain.UpdateUserProductRequest) error {
	const query = `
		update user_products set is_active = $1, deadline_at = $2, updated_at = now() at time zone 'UTC'
		where user_id = $3 and shop_item_id = $4
	`

	_, err := r.db.Exec(ctx, query, req.IsActive, req.Deadline, req.UserID, req.ShopItemID)
	return err
}
