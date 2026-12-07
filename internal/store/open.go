package store

import (
	"context"
	"fmt"

	"github.com/statemap/statemap/internal/config"
)

// Open creates the appropriate Store backend based on the configuration and
// runs pending migrations before returning.
func Open(ctx context.Context, cfg *config.Config) (Store, error) {
	var s Store
	var err error

	switch {
	case cfg.IsPostgres():
		s, err = NewPostgresStore(cfg.DatabaseURL)
		if err != nil {
			return nil, fmt.Errorf("store: open postgres: %w", err)
		}
	case cfg.IsSQLite():
		s, err = NewSQLiteStore(cfg.SQLitePath)
		if err != nil {
			return nil, fmt.Errorf("store: open sqlite: %w", err)
		}
	default:
		return nil, fmt.Errorf("store: no database configured; set DATABASE_URL or SQLITE_PATH")
	}

	if err := s.Ping(ctx); err != nil {
		return nil, fmt.Errorf("store: ping: %w", err)
	}
	if err := s.Migrate(ctx); err != nil {
		return nil, fmt.Errorf("store: migrate: %w", err)
	}
	return s, nil
}
