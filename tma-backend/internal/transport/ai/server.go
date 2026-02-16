package rest

import (
	"net/http"
	"time"

	"tma-backend/internal/app/tgbot_chats/config"
	"tma-backend/internal/pkg/rest-ai/v1"
	"tma-backend/pkg/middleware"

	"fibarium/go-kit/log"
	"fibarium/go-kit/monitoring"
)

type Middlewares []func(next http.Handler) http.Handler

func New(cfg *config.Config, monitoringSvc *monitoring.Metrics, uc Usecases, logger *log.Logger) (*http.Server, error) {
	openapiServer, err := rest.NewServer(
		NewHandler(uc, cfg, logger),
		rest.WithPathPrefix("/api/v1"),
		rest.WithErrorHandler(middleware.ErrorHandler(logger)),
		rest.WithNotFound(middleware.NotFoundErrorHandler),
	)
	if err != nil {
		return nil, err
	}

	apiMetrics := middleware.NewMetrics(monitoringSvc, "tma-ai")
	rateLimiter := middleware.CreateNewLimiter("15-S", 15*time.Minute) //nolint:mnd
	mws := Middlewares{
		log.LoggingContextMiddleware(logger),
		middleware.RealIP,
		middleware.AccessLog(apiMetrics),
		middleware.Recovery,
		rateLimiter.Handler,
		middleware.HTTPServerMiddlewareTimeout(cfg.Rest.ProcessTimeout, "timeout"),
	}

	httpHandle := http.Handler(openapiServer)
	for i := len(mws); i > 0; i-- {
		httpHandle = mws[i-1](httpHandle)
	}

	return &http.Server{
		Addr:              cfg.Rest.Addr,
		Handler:           httpHandle,
		ReadTimeout:       cfg.Rest.ReadTimeout,
		ReadHeaderTimeout: cfg.Rest.ReadHeaderTimeout,
		WriteTimeout:      cfg.Rest.WriteTimeout,
		IdleTimeout:       cfg.Rest.IdleTimeout,
	}, nil
}
