package app

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"web/internal/config"
	"web/internal/provider/postgres"
	"web/internal/transport"

	"fibarium/go-kit/database/pgkit"
	"fibarium/go-kit/log"
	"fibarium/go-kit/monitoring"
	"fibarium/go-kit/pkg/maxprocs"
	"fibarium/go-kit/ready"

	"go.uber.org/zap"
)

func StartService() { //nolint:funlen
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	cfg, err := config.LoadConfig()
	if err != nil {
		panic(err)
	}
	logger := log.New(cfg.Logger, cfg.Service.Environment)

	logger.Info("rest", zap.Any("rest", cfg.Rest))
	logger.Info("static", zap.Any("static", cfg.Static))
	logger.Info("service", zap.Any("service", cfg.Service))
	logger.Info("monitoring", zap.Any("monitoring", cfg.Monitoring))

	maxprocs.Setup(logger)

	readyCounter := ready.NewReadyAuto()
	pgPool, err := pgkit.NewPool(ctx, readyCounter, &cfg.Database)
	if err != nil {
		logger.Fatal("failed connect to pg pool", zap.Error(err))
	}
	repo := postgres.New(pgPool, logger)

	srv := transport.NewServer(cfg, repo, logger)
	metricsSvc := monitoring.NewMetrics(logger)
	monitoringSvc, err := monitoring.New(cfg.Monitoring, metricsSvc, readyCounter)
	if err != nil {
		logger.Fatal("failed create monitoring", zap.Error(err))
	}

	err = GracefullyServe(
		ctx,
		srv,
		monitoringSvc,
		logger,
		func(ctx context.Context) error {
			_ = srv.Shutdown(ctx)
			_ = monitoringSvc.Close(ctx)
			pgPool.Close()
			_ = logger.Sync()
			return nil
		},
	)
	if err != nil {
		logger.Error("couldn't gracefully stop application", zap.Error(err))
		return
	}

	logger.Info("application stopped gracefully")
}

func GracefullyServe(
	ctx context.Context,
	httpServer *http.Server,
	monitoringSvc *monitoring.Service,
	logger *log.Logger,
	teardown func(context.Context) error,
) error {
	signalChan := make(chan os.Signal, 1)
	fail := make(chan error)

	go func() {
		signal.Notify(
			signalChan,
			syscall.SIGHUP,
			syscall.SIGINT,
			syscall.SIGQUIT,
			syscall.SIGTERM,
		)

		<-signalChan
		logger.Info("Interrupting - shutting down...")

		gracefulCtx, cancelShutdown := context.WithTimeout(ctx, time.Minute)
		defer cancelShutdown()
		fail <- teardown(gracefulCtx)
	}()

	go func() {
		if !monitoringSvc.IsEnabled() {
			return
		}

		logger.Info("starting monitoring service")
		err := monitoringSvc.Run()
		switch {
		case err == nil || errors.Is(err, http.ErrServerClosed):
			logger.Info("Stopping web server...")
		case err != nil:
			logger.Fatal("Monitoring service stopped with error", zap.Error(err))
		}
	}()

	go func() {
		logger.Info("Starting static server", zap.String("address", httpServer.Addr))
		err := httpServer.ListenAndServe()
		switch {
		case err == nil || errors.Is(err, http.ErrServerClosed):
			logger.Info("Stopping web server...")
		case err != nil:
			logger.Fatal("Failed to start web server", zap.Error(err))
		}
	}()

	return <-fail
}
