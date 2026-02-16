package tgbot_chats //nolint:revive,stylecheck

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"tma-backend/internal/app/tgbot_chats/config"
	"tma-backend/internal/provider/nats_publisher"
	"tma-backend/internal/provider/postgres"
	"tma-backend/internal/provider/postgres_chats"
	"tma-backend/internal/provider/postgres_indexer"
	"tma-backend/internal/services/user"
	restAI "tma-backend/internal/transport/ai"
	"tma-backend/internal/transport/tgbot_chats"
	"tma-backend/internal/usecase/ai"
	"tma-backend/pkg/worker"

	"fibarium/go-kit/database/pgkit"
	"fibarium/go-kit/log"
	"fibarium/go-kit/monitoring"
	"fibarium/go-kit/pkg/maxprocs"
	"fibarium/go-kit/ready"

	"go.uber.org/zap"
)

func StartService() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	cfg, err := config.LoadConfig()
	if err != nil {
		panic(err)
	}
	logger := log.New(cfg.Logger, cfg.Service.Environment)

	maxprocs.Setup(logger)

	if !cfg.ChatBot.IsValid() {
		logger.Fatal("tg bot config invalid")
	}
	logger.Info("service", zap.Any("service", cfg.Service))
	logger.Info("Nats", zap.Any("nats", cfg.Nats))

	readyCounter := ready.NewReadyAuto()
	pgPool, err := pgkit.NewPool(ctx, readyCounter, &cfg.Database)
	if err != nil {
		logger.Fatal("failed connect to pg pool", zap.Error(err))
	}

	pgPoolIndexer, err := pgkit.NewPool(ctx, readyCounter, &cfg.DatabaseIndexer)
	if err != nil {
		logger.Fatal("failed connect to pg pool indexer", zap.Error(err))
	}

	pgPoolChats, err := pgkit.NewPool(ctx, readyCounter, &cfg.DatabaseChats)
	if err != nil {
		logger.Fatal("failed connect to pg pool history", zap.Error(err))
	}

	eventPublisher, err := nats_publisher.New(cfg.Nats, logger)
	if err != nil {
		logger.Fatal("publisher: couldn't connect to nats", zap.Error(err))
	}

	repo := postgres.New(pgPool, logger)
	repoChats := postgres_chats.New(pgPoolChats, logger)
	repoIndexer := postgres_indexer.New(pgPoolIndexer, logger)
	userSvc := user.New(repo, repoIndexer)
	tgBotChatUs := tgbot_chats.New(repo, repoChats, userSvc, cfg, eventPublisher, logger)
	aiUs := ai.New(repoChats, cfg, logger)

	metricsSvc := monitoring.NewMetrics(logger)
	httpServer, err := restAI.New(&cfg, metricsSvc, restAI.Usecases{AI: aiUs}, logger)
	if err != nil {
		logger.Fatal("failed init rest service", zap.Error(err))
	}

	workerSvc := worker.New(logger)
	syncPollWithDeadlineWorker := worker.NewJob(
		"sync poll with deadlined",
		worker.JobConfig{
			Interval:   10 * time.Minute, //nolint:mnd
			Timeout:    time.Minute,
			Enabled:    true,
			RunOnStart: true,
		},
		func(ctx context.Context) error {
			return tgBotChatUs.SyncPollWithDeadline(ctx)
		},
	)

	workerJobs := []worker.JobI{
		syncPollWithDeadlineWorker,
	}
	err = workerSvc.Start(workerJobs)
	if err != nil {
		logger.Fatal("failed start worker jobs", zap.Error(err))
	}

	err = GracefullyServe(
		ctx,
		httpServer,
		tgBotChatUs,
		logger,
		func(_ context.Context) error {
			_ = httpServer.Shutdown(ctx)
			tgBotChatUs.Stop()
			_ = workerSvc.Stop(ctx)
			_ = logger.Sync()
			pgPoolChats.Close()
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
	tgBotChatUs *tgbot_chats.Service,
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
		logger.Info("Starting TELEGRAM TMA AI API HTTP server", zap.String("address", httpServer.Addr))
		err := httpServer.ListenAndServe()
		switch {
		case err == nil || errors.Is(err, http.ErrServerClosed):
			logger.Info("Stopping web server...")
		case err != nil:
			logger.Fatal("Failed to start web server", zap.Error(err))
		}
	}()

	go func() {
		logger.Info("Starting telegram bot admin")
		if err := tgBotChatUs.Start(ctx); err != nil {
			logger.Fatal("failed to start telegram bot admin", zap.Error(err))
		}
	}()

	return <-fail
}
