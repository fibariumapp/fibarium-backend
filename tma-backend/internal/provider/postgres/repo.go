package postgres

import (
	"context"
	"errors"
	"time"

	"tma-backend/internal/domain"

	"fibarium/go-kit/log"

	"github.com/google/uuid"
	"github.com/hashicorp/golang-lru/v2/expirable"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	jsoniter "github.com/json-iterator/go"
)

var json = jsoniter.ConfigCompatibleWithStandardLibrary

type Repo struct {
	db            *pgxpool.Pool
	logger        *log.Logger
	currencyCache *expirable.LRU[domain.CurrencyType, domain.Currency]
}

func New(pgPool *pgxpool.Pool, logger *log.Logger) *Repo {
	return &Repo{
		db:            pgPool,
		logger:        logger,
		currencyCache: expirable.NewLRU[domain.CurrencyType, domain.Currency](30, nil, 24*time.Hour), //nolint:mnd
	}
}

func (r *Repo) GetConnection() *pgxpool.Pool {
	return r.db
}

func (r *Repo) StartTx(ctx context.Context) (pgx.Tx, error) {
	return r.db.Begin(ctx)
}

func isDuplicateKeyValue(err error) bool {
	var dbErr *pgconn.PgError
	if errors.As(err, &dbErr) {
		return dbErr.Code == "23505"
	}
	return false
}

func (r *Repo) getCurrencyByType(ctx context.Context, currencyType domain.CurrencyType) (domain.Currency, error) {
	item, ok := r.currencyCache.Get(currencyType)
	if ok {
		return item, nil
	}

	var err error
	item, err = r.GetCurrencyByType(ctx, currencyType)
	if err != nil {
		return item, err
	}

	if item.ID != uuid.Nil {
		r.currencyCache.Add(currencyType, item)
		return item, nil
	}

	return item, domain.ErrEntityNotFound
}
