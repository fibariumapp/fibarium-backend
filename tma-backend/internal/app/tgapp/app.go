package tgapp

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"tma-backend/internal/app/tgapp/config"
	"tma-backend/internal/provider/nats"
	"tma-backend/internal/provider/nats_publisher"
	"tma-backend/internal/provider/postgres"
	"tma-backend/internal/provider/postgres_chats"
	"tma-backend/internal/provider/postgres_indexer"
	"tma-backend/internal/provider/redis"
	boosterSvc "tma-backend/internal/services/booster"
	"tma-backend/internal/services/chats"
	"tma-backend/internal/services/indexer"
	"tma-backend/internal/services/matcher"
	"tma-backend/internal/services/referral"
	"tma-backend/internal/services/rewards"
	"tma-backend/internal/services/toncenter"
	"tma-backend/internal/services/user"
	"tma-backend/internal/transport/rest"
	"tma-backend/internal/usecase/auth"
	"tma-backend/internal/usecase/payments"
	tgappUc "tma-backend/internal/usecase/tgapp"
	migrationsChats "tma-backend/migrations/chats"
	migrations "tma-backend/migrations/fibarium"
	migrationsIndexer "tma-backend/migrations/indexer"
	tgapp_auth "tma-backend/pkg/auth/tgapp"
	commonConfig "tma-backend/pkg/config"
	"tma-backend/pkg/swagger"
	"tma-backend/pkg/worker"

	"github.com/go-telegram/bot"
	"fibarium/go-kit/database/pgkit"
	"fibarium/go-kit/log"
	"fibarium/go-kit/monitoring"
	"fibarium/go-kit/pkg/maxprocs"
	"fibarium/go-kit/ready"

	"github.com/dgraph-io/ristretto"
	"github.com/getsentry/sentry-go"
	"github.com/pkg/errors"
	"github.com/tonkeeper/tonapi-go"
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

	maxprocs.Setup(logger)

	logger.Info("Cors", zap.Any("info", cfg.Cors))
	logger.Info("Swagger", zap.Any("swagger", cfg.Swagger))
	logger.Info("Monitoring", zap.Any("monitoring", cfg.Monitoring))
	logger.Info("Service", zap.Any("service", cfg.Service))
	logger.Info("	Nats", zap.Any("nats", cfg.Nats))

	if cfg.Sentry.Enabled {
		err = sentry.Init(sentry.ClientOptions{
			Dsn:              cfg.Sentry.URL,
			TracesSampleRate: 1.0,
		})
		if err != nil {
			logger.Fatal("sentry.Init", zap.Error(err))
		}
		defer sentry.Flush(2 * time.Second) //nolint:mnd

		logger.Info("successful started sentry")
	}

	readyCounter := ready.NewReadyAuto()
	pgPool, err := pgkit.NewPool(ctx, readyCounter, &cfg.Database)
	if err != nil {
		logger.Fatal("failed connect to pg pool", zap.Error(err))
	}

	err = pgkit.UpMigrations(pgPool, migrations.FS)
	if err != nil {
		logger.Fatal("failed to run pg migrations", zap.Error(err))
	}

	pgPoolIndexer, err := pgkit.NewPool(ctx, readyCounter, &cfg.DatabaseIndexer)
	if err != nil {
		logger.Fatal("failed connect to pg pool indexer", zap.Error(err))
	}

	err = pgkit.UpMigrations(pgPoolIndexer, migrationsIndexer.FS)
	if err != nil {
		logger.Fatal("failed to run pg indexer migrations", zap.Error(err))
	}

	pgPoolChats, err := pgkit.NewPool(ctx, readyCounter, &cfg.DatabaseChats)
	if err != nil {
		logger.Fatal("failed connect to pg pool chats", zap.Error(err))
	}

	err = pgkit.UpMigrations(pgPoolChats, migrationsChats.FS)
	if err != nil {
		logger.Fatal("failed to run pg migrations chats tx", zap.Error(err))
	}

	redisClient, err := redis.New(ctx, readyCounter, cfg.Redis)
	if err != nil {
		logger.Fatal("failed connect to redis", zap.Error(err))
	}
	redisRepo := redis.NewRepo(logger, redisClient)

	chatsChecker, err := chats.NewService(cfg.ChatBot)
	if err != nil {
		logger.Fatal("failed create chats bot", zap.Error(err))
	}
	tonCenterSvc := toncenter.NewService(cfg.TonCenter, logger)
	repo := postgres.New(pgPool, logger)
	repoChats := postgres_chats.New(pgPoolChats, logger)
	repoIndexer := postgres_indexer.New(pgPoolIndexer, logger)

	tonApiClient, err := tonapi.NewClient(cfg.TonAPI.URL, tonapi.WithToken(cfg.TonAPI.Token))
	if err != nil {
		logger.Fatal("failed create tonapi client", zap.Error(err))
	}

	cache, err := ristretto.NewCache(&ristretto.Config{
		MaxCost:     10 * 1024 * 1024, // 10 MB max size
		NumCounters: 2000,             // max 2000 items => 20000 counters
		BufferItems: 64,
	})
	if err != nil {
		logger.Fatal("failed init cache", zap.Error(err))
	}

	publisherSvc, err := nats_publisher.New(cfg.Nats, logger)
	if err != nil {
		logger.Fatal("publisher: couldn't connect to nats", zap.Error(err))
	}

	userSvc := user.New(repo, repoIndexer)
	metricsSvc := monitoring.NewMetrics(logger)
	rewardsSvc := rewards.New(publisherSvc, repo, userSvc, cfg.StaticFile, logger)

	indexerSvc := indexer.New(cfg, publisherSvc, repo, repoIndexer, userSvc, tonCenterSvc, logger)
	err = indexerSvc.Start(ctx)
	if err != nil {
		logger.Fatal("indexer: couldn't start indexer", zap.Error(err))
	}

	referralSvc := referral.New(publisherSvc, repo, userSvc, logger)
	err = referralSvc.Start(ctx)
	if err != nil {
		logger.Fatal("referral: couldn't start referral", zap.Error(err))
	}

	botForStories, err := bot.New(cfg.Bot.Token)
	if err != nil {
		logger.Fatal("bot: couldn't start bot for stories", zap.Error(err))
	}

	boosterService := boosterSvc.New(publisherSvc, repo, userSvc, logger)
	tgAppUs := tgappUc.New(
		ctx, botForStories, cfg, cache,
		repo, repoChats, repoIndexer, redisRepo, publisherSvc, userSvc, rewardsSvc,
		tonCenterSvc, tonApiClient, chatsChecker, indexerSvc, boosterService, logger,
	)
	err = tgAppUs.Run(ctx)
	if err != nil {
		logger.Fatal("failed run tgapp usecase", zap.Error(err))
	}

	paymentCfg := payments.Config{Bot: cfg.Bot, ServiceEnvironment: cfg.Service.Environment}
	paymentSvc := payments.New(ctx, paymentCfg, repo, publisherSvc, userSvc, logger)
	err = paymentSvc.CreateBot()
	if err != nil {
		logger.Fatal("failed create bot for payments", zap.Error(err))
	}

	err = paymentSvc.CreatePreloads(ctx)
	if err != nil {
		logger.Fatal("failed create preloads for payments", zap.Error(err))
	}

	matcherSvc := matcher.New(publisherSvc, repo, repoChats, userSvc, chatsChecker, tonCenterSvc, tonApiClient, commonConfig.Bot{Token: cfg.ChatBot.Token}, logger)
	err = matcherSvc.Start(ctx)
	if err != nil {
		logger.Fatal("matcherSvc: couldn't create matcher service", zap.Error(err))
	}

	eventSubscriber := nats.NewSubscriber(
		cfg.Nats, logger, tgAppUs, metricsSvc, matcherSvc, rewardsSvc, referralSvc, indexerSvc, boosterService,
	)
	if err = eventSubscriber.Start(ctx); err != nil {
		logger.Fatal("failed start event subscriber", zap.Error(err))
	}

	authCfg := auth.Config{
		BotToken:    cfg.Bot.Token,
		Environment: cfg.Service.Environment,
		Auth:        cfg.Auth,
	}
	authUs := auth.New(repo, redisRepo, publisherSvc, authCfg, logger)
	authSvc := tgapp_auth.New(cfg.Auth, authUs, logger)
	monitoringSvc, err := monitoring.New(cfg.Monitoring, metricsSvc, readyCounter)
	if err != nil {
		logger.Fatal("failed create monitoring", zap.Error(err))
	}

	httpServer, err := rest.New(cfg, metricsSvc, authSvc, rest.Usecases{Auth: authUs, TgApp: tgAppUs, PaymentSvc: paymentSvc}, logger)
	if err != nil {
		logger.Fatal("failed init rest service", zap.Error(err))
	}

	swaggerServer, err := swagger.New(cfg.Swagger)
	if err != nil {
		logger.Fatal("failed init swagger service", zap.Error(err))
	}

	workerSvc := worker.New(logger)

	updateGameSpinsWorker := worker.NewJob(
		"update game spins worker",
		worker.JobConfig{
			Interval:   10 * time.Minute, //nolint:mnd
			Timeout:    time.Minute,
			Enabled:    true,
			RunOnStart: true,
		},
		func(ctx context.Context) error {
			return tgAppUs.UpdateUserGameSpins(ctx)
		},
	)

	guildMembersCheckWorker := worker.NewJob(
		"guild members check worker",
		worker.JobConfig{
			Interval:   time.Hour,
			Timeout:    time.Minute,
			Enabled:    true,
			RunOnStart: true,
		},
		func(ctx context.Context) error {
			return matcherSvc.CheckGuildMembers(ctx)
		},
	)

	createBoosterForUserWorker := worker.NewJob(
		"create booster for user",
		worker.JobConfig{
			Interval:   time.Hour,
			Timeout:    time.Hour,
			Enabled:    true,
			RunOnStart: true,
		},
		func(ctx context.Context) error {
			return tgAppUs.WorkerStartBooster(ctx)
		},
	)

	disableBoosterForUserWorker := worker.NewJob(
		"disable booster for user",
		worker.JobConfig{
			Interval:   time.Hour,
			Timeout:    time.Hour,
			Enabled:    true,
			RunOnStart: true,
		},
		func(ctx context.Context) error {
			return tgAppUs.WorkerDisableBooster(ctx)
		},
	)

	frensOwnerCheckWorker := worker.NewJob(
		"frens owner check worker",
		worker.JobConfig{
			Interval:   time.Hour,
			Timeout:    time.Hour,
			Enabled:    true,
			RunOnStart: true,
		},
		func(ctx context.Context) error {
			return indexerSvc.WorkerFibariumFrensOwnership(ctx)
		},
	)

	workerJobs := []worker.JobI{
		updateGameSpinsWorker,
		guildMembersCheckWorker,
		createBoosterForUserWorker,
		disableBoosterForUserWorker,
		frensOwnerCheckWorker,
	}
	err = workerSvc.Start(workerJobs)
	if err != nil {
		logger.Fatal("failed start worker jobs", zap.Error(err))
	}

	err = GracefullyServe(
		ctx,
		httpServer,
		monitoringSvc,
		swaggerServer,
		logger,
		func(ctx context.Context) error {
			referralSvc.Close()
			_ = httpServer.Shutdown(ctx)
			_ = monitoringSvc.Close(ctx)
			_ = swaggerServer.Close(ctx)
			paymentSvc.Stop()
			pgPool.Close()
			pgPoolIndexer.Close()
			pgPoolChats.Close()
			_ = redisClient.Close()
			cache.Close()
			_ = eventSubscriber.Stop(ctx)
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
	swaggerServer *swagger.Service,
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
		logger.Info("Starting TELEGRAM TMA API HTTP server", zap.String("address", httpServer.Addr))
		err := httpServer.ListenAndServe()
		switch {
		case err == nil || errors.Is(err, http.ErrServerClosed):
			logger.Info("Stopping web server...")
		case err != nil:
			logger.Fatal("Failed to start web server", zap.Error(err))
		}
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
		if !swaggerServer.IsEnabled() {
			return
		}

		logger.Info("Starting Swagger server", zap.String("address", swaggerServer.Address()))
		err := swaggerServer.Run()
		switch {
		case err == nil || errors.Is(err, http.ErrServerClosed):
			logger.Info("Stopping swagger server...")
		case err != nil:
			logger.Fatal("Failed to start swagger server", zap.Error(err))
		}
	}()

	return <-fail
}
