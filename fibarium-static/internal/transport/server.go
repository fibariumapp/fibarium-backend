package transport

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"web/internal/config"
	"web/internal/provider/postgres"

	"fibarium/go-kit/log"

	"github.com/gorilla/mux"
	"go.uber.org/zap"
)

const staticDir = "static"

type Middlewares []func(next http.Handler) http.Handler

func NewServer(cfg *config.Config, repo *postgres.Repo, logger *log.Logger) *http.Server {
	handler := NewHandler(cfg, repo, logger)
	err := handler.Start(context.Background())
	if err != nil {
		panic(err)
	}

	router := mux.NewRouter()

	router.HandleFunc("/data/frens/{index}", handler.GetFrensMetadata).Methods(http.MethodGet)

	staticServer := http.FileServer(http.Dir(staticDir))
	router.PathPrefix("/").Handler(http.StripPrefix("/", staticServer))

	maxAge := fmt.Sprintf("max-age=%.0f", cfg.Static.Cache.Seconds())
	mws := Middlewares{
		Recovery,
		Protection,
		SPAHandler(maxAge, logger),
		HTTPServerMiddlewareTimeout(cfg.Rest.ProcessTimeout, "timeout"),
	}

	httpHandle := http.Handler(router)
	for i := len(mws); i > 0; i-- {
		httpHandle = mws[i-1](httpHandle)
	}

	srv := &http.Server{
		Handler:           httpHandle,
		Addr:              cfg.Rest.Addr,
		WriteTimeout:      cfg.Rest.WriteTimeout,
		ReadTimeout:       cfg.Rest.ReadTimeout,
		ReadHeaderTimeout: cfg.Rest.ReadHeaderTimeout,
	}

	return srv
}

func notFoundError(w http.ResponseWriter) {
	http.Error(w, "file not found", http.StatusNotFound)
}

func allowedExtension(name string) bool {
	ext := strings.ToLower(filepath.Ext(name))
	switch ext {
	case ".png", ".jpg", ".jpeg", ".svg":
		return true
	default:
		return false
	}
}

func SPAHandler(maxAge string, logger *log.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if strings.HasPrefix(r.URL.Path, "/data/") {
				next.ServeHTTP(w, r)
				return
			}

			if r.URL.Path == "/" {
				notFoundError(w)
				return
			}

			stat, err := os.Stat(staticDir + r.URL.Path)
			if err != nil || stat.IsDir() {
				logger.Info("error middleware", zap.Error(err))
				notFoundError(w)
				return
			}

			if !allowedExtension(stat.Name()) {
				logger.Info("error extension", zap.String("name", stat.Name()))
				notFoundError(w)
				return
			}

			w.Header().Add("Cache-Control", maxAge)
			w.Header().Add("Cache-Control", "public")
			next.ServeHTTP(w, r)
		})
	}
}
