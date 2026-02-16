package swagger

import (
	"context"
	"net/http"
	"sync"
	"time"

	"tma-backend/pkg/config"
	mw "tma-backend/pkg/middleware"

	"github.com/go-openapi/runtime/middleware"
)

type Service struct {
	server    *http.Server
	cfg       config.Swagger
	enabled   bool
	mu        sync.RWMutex
	isRunning bool
}

func (s *Service) serveSwagger(res http.ResponseWriter, req *http.Request) {
	http.ServeFile(res, req, s.cfg.FilePath)
}

func New(cfg config.Swagger) (*Service, error) {
	mux := http.NewServeMux()
	service := &Service{
		cfg:     cfg,
		enabled: cfg.Enabled && cfg.IsValid(),
	}

	mux.Handle(cfg.PrefixPathURL+"/docs", middleware.SwaggerUI(middleware.SwaggerUIOpts{
		SpecURL: cfg.PrefixPathURL + "/swagger.yml",
		Path:    cfg.PrefixPathURL + "/docs",
	}, nil))
	mux.HandleFunc(cfg.PrefixPathURL+"/swagger.yml", service.serveSwagger)

	service.server = &http.Server{
		Addr:              cfg.Addr,
		Handler:           mw.NoCache(mux),
		ReadHeaderTimeout: time.Second,
		ReadTimeout:       5 * time.Second, //nolint:mnd
		WriteTimeout:      5 * time.Second, //nolint:mnd
		IdleTimeout:       5 * time.Second, //nolint:mnd
	}

	return service, nil
}

func (s *Service) Run() error {
	if !s.enabled {
		return nil
	}

	s.mu.Lock()
	if s.isRunning {
		s.mu.Unlock()
		return nil
	}
	s.isRunning = true
	s.mu.Unlock()
	return s.server.ListenAndServe()
}

func (s *Service) Close(ctx context.Context) error {
	if s.isRunning {
		s.mu.Lock()
		s.isRunning = false
		s.mu.Unlock()
		return s.server.Shutdown(ctx)
	}

	return nil
}

func (s *Service) Address() string {
	return s.server.Addr
}

func (s *Service) IsEnabled() bool {
	return s.enabled
}
