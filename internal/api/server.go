// Package api implements the StateMap REST API using chi.
package api

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/rs/zerolog"

	"github.com/statemap/statemap/internal/api/handler"
	"github.com/statemap/statemap/internal/rpc"
	"github.com/statemap/statemap/internal/store"
)

// Config holds API server configuration.
type Config struct {
	Addr           string
	PageSizeMax    int
	Network        string
	ReadTimeout    time.Duration
	WriteTimeout   time.Duration
	IdleTimeout    time.Duration
}

// DefaultConfig returns sensible defaults.
func DefaultConfig() Config {
	return Config{
		Addr:         "0.0.0.0:8080",
		PageSizeMax:  500,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  120 * time.Second,
	}
}

// Server is the HTTP server.
type Server struct {
	cfg    Config
	store  store.Store
	client *rpc.Client
	log    zerolog.Logger
	srv    *http.Server
}

// New creates a Server and registers all routes.
func New(cfg Config, s store.Store, client *rpc.Client, log zerolog.Logger) *Server {
	srv := &Server{
		cfg:    cfg,
		store:  s,
		client: client,
		log:    log,
	}

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(requestLogger(log))
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(25 * time.Second))
	r.Use(corsMiddleware)

	// Rate limiter: 100 requests/minute per client IP.
	rl := newRateLimit(100)
	r.Use(rl.Middleware)

	h := handler.New(s, client, cfg.PageSizeMax, log)
	r.Route("/v1", func(r chi.Router) {
		r.Get("/health", h.Health)
		r.Get("/contracts", h.GetContractsListing)
		r.Get("/contracts/{contractId}/entries", h.ListEntries)
		r.Get("/contracts/{contractId}/summary", h.GetContractSummary)
		r.Get("/contracts/{contractId}/export", h.ExportEntries)
		r.Get("/contracts/{contractId}/wasm", h.GetContractWasmRefs)
		r.Get("/entries/{ledgerKeyHash}", h.GetEntry)
		r.Get("/entries/{ledgerKeyHash}/history", h.GetEntryHistory)
		r.Get("/entries/by-prefix/{hashPrefix}", h.GetEntryByHashPrefix)
		r.Get("/expiring", h.ListExpiring)
	})

	srv.srv = &http.Server{
		Addr:         cfg.Addr,
		Handler:      r,
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
		IdleTimeout:  cfg.IdleTimeout,
	}
	return srv
}

// ListenAndServe starts the HTTP server. It blocks until the server stops.
func (s *Server) ListenAndServe() error {
	s.log.Info().Str("addr", s.cfg.Addr).Msg("API server listening")
	return s.srv.ListenAndServe()
}

// Close gracefully shuts down the server.
func (s *Server) Close() error {
	return s.srv.Close()
}

// requestLogger returns a chi middleware that logs each request with zerolog.
func requestLogger(log zerolog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
			t1 := time.Now()
			defer func() {
				log.Info().
					Str("method", r.Method).
					Str("path", r.URL.Path).
					Int("status", ww.Status()).
					Dur("duration", time.Since(t1)).
					Str("request_id", middleware.GetReqID(r.Context())).
					Msg("request")
			}()
			next.ServeHTTP(ww, r)
		})
	}
}
