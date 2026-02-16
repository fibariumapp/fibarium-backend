package psql

import (
	"context"
	"fmt"
	"time"

	"github.com/docker/go-connections/nat"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
	"fibarium/go-kit/testkit/common"
)

const (
	defaultImage          = "timescale/timescaledb:2.19.3-pg17"
	DefaultPort           = "5432/tcp"
	defaultStartupTimeout = 2 * time.Minute
)

const (
	dbName = "test"
	dbUser = "test"
	dbPass = "test"
)

type Environment struct {
	testcontainers.Container
	Host string
	Port string
	Name string
	User string
	Pass string
}

func (e *Environment) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		e.Host, e.Port, e.User, e.Pass, e.Name,
	)
}

func NewPostgresContainer(ctx context.Context, opts ...testcontainers.ContainerCustomizer) (*Environment, error) {
	initCtx, cancel := context.WithTimeout(ctx, defaultStartupTimeout)
	defer cancel()

	req := testcontainers.GenericContainerRequest{
		ContainerRequest: testcontainers.ContainerRequest{
			Name:              "timescale",
			Image:             defaultImage,
			ExposedPorts:      []string{DefaultPort},
			ImageSubstitutors: common.ImageSubstitutes(),
			Cmd:               []string{"postgres", "-c", "fsync=off"},
			Env: map[string]string{
				"POSTGRES_DB":       dbName,
				"POSTGRES_USER":     dbUser,
				"POSTGRES_PASSWORD": dbPass,
			},
			WaitingFor: wait.ForAll(
				wait.ForLog("database system is ready to accept connections").
					WithStartupTimeout(defaultStartupTimeout),
				wait.ForListeningPort(DefaultPort).
					WithStartupTimeout(defaultStartupTimeout),
				wait.ForSQL(DefaultPort, "pgx", func(host string, port nat.Port) string {
					return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
						dbUser, dbPass, host, port.Port(), dbName)
				}).WithStartupTimeout(defaultStartupTimeout).WithQuery("SELECT 1"),
			).WithDeadline(defaultStartupTimeout),
		},
		Started: true,
		Reuse:   true,
	}

	for _, opt := range opts {
		if err := opt.Customize(&req); err != nil {
			return nil, fmt.Errorf("failed to customize container: %w", err)
		}
	}

	container, err := testcontainers.GenericContainer(initCtx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to start container: %w", err)
	}

	port, err := container.MappedPort(ctx, DefaultPort)
	if err != nil {
		return nil, fmt.Errorf("failed to get mapped port: %w", err)
	}

	host, err := container.Host(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get host: %w", err)
	}

	return &Environment{
		Container: container,
		Host:      host,
		Port:      port.Port(),
		Pass:      dbPass,
		Name:      dbName,
		User:      dbUser,
	}, nil
}
