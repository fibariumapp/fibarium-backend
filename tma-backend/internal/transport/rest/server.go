package rest

import (
	"net/http"
	"time"

	"tma-backend/internal/app/tgapp/config"
	"tma-backend/internal/pkg/rest/v1"
	tgappAuth "tma-backend/pkg/auth/tgapp"
	"tma-backend/pkg/middleware"

	"fibarium/go-kit/constants"
	"fibarium/go-kit/log"
	"fibarium/go-kit/monitoring"

	"github.com/rs/cors"
)

var r204NoContent = &rest.R204NoContent{}

type Middlewares []func(next http.Handler) http.Handler

func New(cfg *config.Config, monitoringSvc *monitoring.Metrics, authSvc *tgappAuth.Service, uc Usecases, logger *log.Logger) (*http.Server, error) {
	openapiServer, err := rest.NewServer(
		NewHandler(uc, cfg, logger),
		authSvc,
		rest.WithPathPrefix("/api/v1"),
		rest.WithErrorHandler(middleware.ErrorHandler(logger)),
		rest.WithNotFound(middleware.NotFoundErrorHandler),
	)
	if err != nil {
		return nil, err
	}

	corsCfg := cors.Options{
		AllowedOrigins:   cfg.Cors.AllowedOrigins,
		AllowedHeaders:   cfg.Cors.AllowedHeaders,
		AllowCredentials: cfg.Cors.AllowCredentials,
		AllowedMethods:   cfg.Cors.AllowedMethods,
		ExposedHeaders:   cfg.Cors.ExposedHeaders,
		MaxAge:           cfg.Cors.MaxAge,
	}

	if cfg.Cors.Debug && cfg.Service.Environment != constants.ServiceEnvironmentProd {
		corsCfg.Debug = true
	}

	apiMetrics := middleware.NewMetrics(monitoringSvc, "tma-backend-api")
	rateLimiter := middleware.CreateNewLimiter("10-S", 15*time.Minute) //nolint:mnd
	mws := Middlewares{
		log.LoggingContextMiddleware(logger),
		middleware.RealIP,
		middleware.AccessLog(apiMetrics),
		middleware.Recovery,
		rateLimiter.Handler,
		cors.New(corsCfg).Handler,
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
