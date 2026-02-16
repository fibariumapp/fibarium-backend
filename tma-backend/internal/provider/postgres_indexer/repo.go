package postgres_indexer //nolint:revive,stylecheck

import (
	"fibarium/go-kit/log"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repo struct {
	db     *pgxpool.Pool
	logger *log.Logger
}

func New(pgPool *pgxpool.Pool, logger *log.Logger) *Repo {
	return &Repo{
		db:     pgPool,
		logger: logger,
	}
}

func (r *Repo) GetConnection() *pgxpool.Pool {
	return r.db
}
