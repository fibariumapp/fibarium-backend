package psql_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
	"fibarium/go-kit/testkit/database/psql"
)

func TestNewPostgresContainer(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Minute)
	defer cancel()
	container, err := psql.NewPostgresContainer(
		ctx,
		testcontainers.WithWaitStrategy(wait.ForListeningPort(psql.DefaultPort)),
	)
	assert.Nil(t, err)

	psqlInfo := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		container.Host, container.Port, container.User, container.Pass, container.Name)
	db, err := pgxpool.New(ctx, psqlInfo)
	assert.Nil(t, err)

	t.Cleanup(func() {
		db.Close()
		_ = container.Terminate(ctx)
	})

	err = db.Ping(ctx)
	assert.Nil(t, err)
}
