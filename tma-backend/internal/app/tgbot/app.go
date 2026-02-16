package tgbot

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"tma-backend/internal/app/tgbot/config"
	"tma-backend/internal/provider/nats_publisher"
	"tma-backend/internal/provider/postgres"
	"tma-backend/internal/provider/postgres_indexer"
	"tma-backend/internal/services/user"
	"tma-backend/internal/transport/tgbot"
	"tma-backend/internal/usecase/payments"
	migrations "tma-backend/migrations/fibarium"

	"fibarium/go-kit/database/pgkit"
	"fibarium/go-kit/log"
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

	if !cfg.Bot.IsValid() {
		logger.Fatal("tg bot config invalid")
	}

	publisherSvc, err := nats_publisher.New(cfg.Nats, logger)
	if err != nil {
		logger.Fatal("publisher: couldn't connect to nats", zap.Error(err))
	}

	readyCounter := ready.NewReadyAuto()
	pgPool, err := pgkit.NewPool(ctx, readyCounter, &cfg.Database)
	if err != nil {
		logger.Fatal("failed connect to pg pool", zap.Error(err))
	}

	pgPoolIndexer, err := pgkit.NewPool(ctx, readyCounter, &cfg.DatabaseIndexer)
	if err != nil {
		logger.Fatal("failed connect to pg pool indexer", zap.Error(err))
	}
	repoIndexer := postgres_indexer.New(pgPoolIndexer, logger)

	err = pgkit.UpMigrations(pgPool, migrations.FS)
	if err != nil {
		logger.Fatal("failed to run pg migrations", zap.Error(err))
	}
	dbRepo := postgres.New(pgPool, logger)

	//redisClient, err := redis.New(ctx, readyCounter, cfg.Redis)
	//if err != nil {
	//	logger.Fatal("failed connect to redis", zap.Error(err))
	//}
	//redisRepo := redis.NewRepo(logger, redisClient)

	userSvc := user.New(dbRepo, repoIndexer)
	paymentCfg := payments.Config{Bot: cfg.Bot, ServiceEnvironment: cfg.Service.Environment}
	paymentSvc := payments.New(ctx, paymentCfg, dbRepo, publisherSvc, userSvc, logger)
	tgBotUs := tgbot.New(&cfg, dbRepo, userSvc, paymentSvc, publisherSvc, logger)

	err = GracefullyServe(
		ctx,
		tgBotUs,
		logger,
		func(_ context.Context) error {
			tgBotUs.Stop()
			paymentSvc.Stop()
			_ = logger.Sync()
			pgPool.Close()
			pgPoolIndexer.Close()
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
	tgBotUs *tgbot.Service,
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
		logger.Info("Starting telegram bot")
		if err := tgBotUs.Start(ctx); err != nil {
			logger.Fatal("failed to start telegram bot", zap.Error(err))
		}
	}()

	return <-fail
}
