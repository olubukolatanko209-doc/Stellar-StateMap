// Command ingester is the long-running StateMap ingestion daemon. It streams
// LedgerCloseMeta from either the Stellar RPC endpoint (live tail) or a Galexie
// data lake (backfill), extracts contract storage changes, and writes them to
// the configured database.
//
// The ingester is intentionally separate from the API server so they can be
// scaled and deployed independently. Both read from the same database.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/rs/zerolog"
	"github.com/spf13/viper"

	"github.com/statemap/statemap/internal/config"
	"github.com/statemap/statemap/internal/ingester"
	"github.com/statemap/statemap/internal/ingester/backend"
	"github.com/statemap/statemap/internal/reconciler"
	"github.com/statemap/statemap/internal/rpc"
	"github.com/statemap/statemap/internal/store"
	"github.com/statemap/statemap/internal/watchdog"
)

// version is set at build time via -ldflags.
var version = "dev"

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "ingester:", err)
		os.Exit(1)
	}
}

func run() error {
	// Load configuration.
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	viper.AutomaticEnv()

	// Auto-load .env from the working directory.
	viper.SetConfigName(".env")
	viper.SetConfigType("env")
	viper.AddConfigPath(".")
	_ = viper.ReadInConfig()

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("config: %w", err)
	}

	// Initialise logger.
	level, _ := zerolog.ParseLevel(cfg.LogLevel)
	var log zerolog.Logger
	if cfg.LogFormat == config.LogFormatJSON {
		log = zerolog.New(os.Stdout).Level(level).With().Timestamp().Logger()
	} else {
		log = zerolog.New(zerolog.NewConsoleWriter()).Level(level).With().Timestamp().Logger()
	}

	log.Info().Str("version", version).Str("network", string(cfg.Network)).Msg("ingester starting")

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	// Open the store.
	s, err := store.Open(ctx, cfg)
	if err != nil {
		return fmt.Errorf("store: %w", err)
	}
	defer s.Close()

	// Build the backend.
	client := rpc.NewClient(cfg.RPCURL)
	var b backend.LedgerBackend

	if cfg.DatastoreType != "" {
		log.Info().
			Str("datastore_type", string(cfg.DatastoreType)).
			Str("datastore_path", cfg.DatastorePath).
			Msg("using data-lake backend for backfill")
		b = backend.NewDataLakeBackend(backend.DataLakeConfig{
			BaseURL: buildDataLakeURL(cfg),
			Network: string(cfg.Network),
		})
	} else {
		log.Info().Str("rpc_url", cfg.RPCURL).Msg("using RPC backend for live tail")
		b = backend.NewRPCBackend(client)
	}

	// Build the ingester.
	watchSet := ingester.NewWatchSet(cfg.WatchContracts)
	ing := ingester.New(ingester.Config{
		Network:        string(cfg.Network),
		WatchContracts: watchSet,
		LedgerBuffer:   cfg.IngesterLedgerBuffer,
	}, b, s, log)

	// Run the reconciler in the background if configured.
	if cfg.ReconcileInterval > 0 {
		rec := reconciler.New(reconciler.Config{
			Network:    string(cfg.Network),
			SampleSize: cfg.ReconcileSampleSize,
			Interval:   cfg.ReconcileInterval,
		}, s, client, log)
		go func() {
			if err := rec.Run(ctx); err != nil {
				log.Error().Err(err).Msg("reconciler stopped")
			}
		}()
	}

	// Run the expiry watchdog with the default log notifier.
	watchInterval := time.Duration(5 * time.Minute)
	wd := watchdog.New(watchdog.Config{
		CheckInterval:  watchInterval,
		WithinLedgers:  60_480, // ~3.5 days at 5s/ledger
	}, s, client, log, watchdog.NewLogNotifier(log))
	go func() {
		if err := wd.Run(ctx); err != nil {
			log.Error().Err(err).Msg("watchdog stopped")
		}
	}()

	// Determine start ledger from cursor or use current tip.
	cm := NewCursorManager(string(cfg.Network))
	var startSeq int64
	if latest, latestErr := client.GetLatestLedger(ctx); latestErr != nil {
		return fmt.Errorf("get latest ledger: %w", latestErr)
	} else {
		var resumed bool
		startSeq, resumed = cm.StartLedger(ctx, s, latest.Sequence)
		if resumed {
			log.Info().Int64("start_ledger", startSeq).Msg("resuming from stored cursor")
		} else {
			log.Info().Int64("start_ledger", startSeq).Msg("no cursor found, starting from 7 days ago")
		}
	}

	return ing.Run(ctx, startSeq)
}

// buildDataLakeURL constructs the base URL for the data lake backend.
func buildDataLakeURL(cfg *config.Config) string {
	switch cfg.DatastoreType {
	case config.DatastoreS3:
		return fmt.Sprintf("https://%s.s3.%s.amazonaws.com", cfg.DatastorePath, cfg.AWSRegion)
	case config.DatastoreGCS:
		return fmt.Sprintf("https://storage.googleapis.com/%s", cfg.DatastorePath)
	case config.DatastoreFile:
		return "file://" + cfg.DatastorePath
	default:
		return cfg.DatastorePath
	}
}
