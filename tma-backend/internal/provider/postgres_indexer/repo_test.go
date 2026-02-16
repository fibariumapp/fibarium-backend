package postgres_indexer_test

import (
	"context"
	"testing"
	"time"

	pRepo "tma-backend/internal/provider/postgres_indexer"
	migrations "tma-backend/migrations/indexer"

	"fibarium/go-kit/constants"
	"fibarium/go-kit/database/pgkit"
	"fibarium/go-kit/log"
	"fibarium/go-kit/pkg/shutdown"
	"fibarium/go-kit/ready"
	"fibarium/go-kit/testkit/database/psql"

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
}

func (s *TestSuite) TearDownSuite() {
	s.ctxShutdown.Stop()
	s.pgPool.Close()
	_ = s.dbEnv.Terminate(context.Background())
}
