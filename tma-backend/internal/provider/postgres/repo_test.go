package postgres_test

import (
	"context"
	"testing"
	"time"

	pRepo "tma-backend/internal/provider/postgres"
	"tma-backend/internal/services/preload/currencies"
	"tma-backend/internal/services/preload/shops"
	migrations "tma-backend/migrations/fibarium"
	"tma-backend/pkg/testkit/database/psql"

	"fibarium/go-kit/constants"
	"fibarium/go-kit/database/pgkit"
	"fibarium/go-kit/log"
	"fibarium/go-kit/pkg/shutdown"
	"fibarium/go-kit/ready"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/suite"
)

func TestRepositorySuite(t *testing.T) {
	suite.Run(t, new(TestSuite))
}

type TestSuite struct {
	suite.Suite

	ctxShutdown shutdown.Shutdown
	repo        *pRepo.Repo
	dbEnv       *psql.Environment
	logger      *log.Logger
	pgPool      *pgxpool.Pool
}

func (s *TestSuite) SetupSuite() {
	s.logger = log.New(log.Config{LogLevel: "info"}, constants.ServiceEnvironmentDev)

	s.ctxShutdown = shutdown.New(context.Background())
	ctx, cancel := context.WithTimeout(s.ctxShutdown.Ctx(), 15*time.Minute)
	defer cancel()

	var err error
	s.dbEnv, err = psql.NewPostgresContainer(ctx)
	s.NoError(err)

	readyCounter := ready.NewReadyAuto()
	s.pgPool, err = pgkit.NewPool(ctx, readyCounter, &pgkit.Config{
		URL:      s.dbEnv.DSN(),
		MinConns: 1,
		MaxConns: 1,
	})
	s.NoError(err)

	err = pgkit.UpMigrations(s.pgPool, migrations.FS)
	s.NoError(err)

	s.repo = pRepo.New(s.pgPool, s.logger)

	cur, err := currencies.GetCurrencies(constants.ServiceEnvironmentDev)
	s.NoError(err)

	err = s.repo.CreateCurrencies(ctx, cur...)
	s.NoError(err)

	shop, err := shops.GetSpinnerShopItemList(constants.ServiceEnvironmentDev)
	s.NoError(err)

	err = s.repo.CreateShopItemList(ctx, shop...)
	s.NoError(err)
}

func (s *TestSuite) TearDownSuite() {
	s.ctxShutdown.Stop()
	s.pgPool.Close()
	_ = s.dbEnv.Terminate(context.Background())
}
