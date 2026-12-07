// Package config loads and validates StateMap runtime configuration from
// environment variables and an optional .env file.
package config

import (
	"fmt"
	"strings"
	"time"

	"github.com/spf13/viper"
)

// Network identifies which Stellar network to connect to.
type Network string

const (
	NetworkMainnet Network = "mainnet"
	NetworkTestnet Network = "testnet"
)

// DatastoreType identifies the ledger data-lake backend.
type DatastoreType string

const (
	DatastoreS3   DatastoreType = "S3"
	DatastoreGCS  DatastoreType = "GCS"
	DatastoreFile DatastoreType = "FILE"
)

// LogFormat controls structured log output.
type LogFormat string

const (
	LogFormatText LogFormat = "text"
	LogFormatJSON LogFormat = "json"
)

// Config holds all runtime configuration for StateMap.
type Config struct {
	Network Network

	// RPC
	RPCURL string

	// Data lake (backfill)
	DatastoreType DatastoreType
	DatastorePath string
	AWSRegion     string

	// Database
	DatabaseURL string
	SQLitePath  string

	// Ingester
	WatchContracts      []string
	IngesterLedgerBuffer int

	// API
	APIAddr        string
	APIPageSizeMax int

	// Timing
	LedgerCloseSeconds int
	LedgerCloseDuration time.Duration

	// Reconciliation
	ReconcileIntervalSeconds int
	ReconcileInterval        time.Duration
	ReconcileSampleSize      int

	// Watchdog
	WatchdogIntervalSeconds int
	WatchdogInterval        time.Duration
	WatchdogWithinLedgers   int64

	// Logging
	LogLevel  string
	LogFormat LogFormat
}

// Load reads configuration from environment variables (and an optional .env
// file loaded by the caller). It returns an error if required fields are missing
// or values are invalid.
func Load() (*Config, error) {
	v := viper.New()
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	setDefaults(v)

	cfg := &Config{
		Network:              Network(v.GetString("NETWORK")),
		RPCURL:               v.GetString("RPC_URL"),
		DatastoreType:        DatastoreType(v.GetString("DATASTORE_TYPE")),
		DatastorePath:        v.GetString("DATASTORE_PATH"),
		AWSRegion:            v.GetString("AWS_REGION"),
		DatabaseURL:          v.GetString("DATABASE_URL"),
		SQLitePath:           v.GetString("SQLITE_PATH"),
		IngesterLedgerBuffer: v.GetInt("INGESTER_LEDGER_BUFFER"),
		APIAddr:              v.GetString("API_ADDR"),
		APIPageSizeMax:       v.GetInt("API_PAGE_SIZE_MAX"),
		LedgerCloseSeconds:   v.GetInt("LEDGER_CLOSE_SECONDS"),
		ReconcileIntervalSeconds: v.GetInt("RECONCILE_INTERVAL_SECONDS"),
		ReconcileSampleSize:  v.GetInt("RECONCILE_SAMPLE_SIZE"),
		WatchdogIntervalSeconds: v.GetInt("WATCHDOG_INTERVAL_SECONDS"),
		WatchdogWithinLedgers:    v.GetInt64("WATCHDOG_WITHIN_LEDGERS"),
		LogLevel:             v.GetString("LOG_LEVEL"),
		LogFormat:            LogFormat(v.GetString("LOG_FORMAT")),
	}

	rawContracts := v.GetString("WATCH_CONTRACTS")
	if rawContracts != "" {
		for _, c := range strings.Split(rawContracts, ",") {
			c = strings.TrimSpace(c)
			if c != "" {
				cfg.WatchContracts = append(cfg.WatchContracts, c)
			}
		}
	}

	cfg.LedgerCloseDuration = time.Duration(cfg.LedgerCloseSeconds) * time.Second
	cfg.ReconcileInterval = time.Duration(cfg.ReconcileIntervalSeconds) * time.Second
	cfg.WatchdogInterval = time.Duration(cfg.WatchdogIntervalSeconds) * time.Second

	if err := cfg.validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

func setDefaults(v *viper.Viper) {
	v.SetDefault("NETWORK", "testnet")
	v.SetDefault("RPC_URL", "https://soroban-testnet.stellar.org")
	v.SetDefault("DATASTORE_TYPE", "")
	v.SetDefault("DATASTORE_PATH", "")
	v.SetDefault("AWS_REGION", "us-east-1")
	v.SetDefault("DATABASE_URL", "")
	v.SetDefault("SQLITE_PATH", "")
	v.SetDefault("INGESTER_LEDGER_BUFFER", 1000)
	v.SetDefault("API_ADDR", "0.0.0.0:8080")
	v.SetDefault("API_PAGE_SIZE_MAX", 500)
	v.SetDefault("LEDGER_CLOSE_SECONDS", 5)
	v.SetDefault("RECONCILE_INTERVAL_SECONDS", 3600)
	v.SetDefault("RECONCILE_SAMPLE_SIZE", 200)
	v.SetDefault("WATCHDOG_INTERVAL_SECONDS", 300)
	v.SetDefault("WATCHDOG_WITHIN_LEDGERS", 60480)
	v.SetDefault("LOG_LEVEL", "info")
	v.SetDefault("LOG_FORMAT", "text")
}

func (c *Config) validate() error {
	switch c.Network {
	case NetworkMainnet, NetworkTestnet:
	default:
		return fmt.Errorf("config: NETWORK must be 'mainnet' or 'testnet', got %q", c.Network)
	}

	if c.RPCURL == "" {
		return fmt.Errorf("config: RPC_URL is required")
	}

	if c.DatabaseURL == "" && c.SQLitePath == "" {
		return fmt.Errorf("config: one of DATABASE_URL or SQLITE_PATH is required")
	}

	if c.ReconcileSampleSize > 200 {
		return fmt.Errorf("config: RECONCILE_SAMPLE_SIZE must be <= 200 (RPC batch limit)")
	}

	return nil
}

// IsPostgres reports whether the config points at a Postgres database.
func (c *Config) IsPostgres() bool {
	return c.DatabaseURL != ""
}

// IsSQLite reports whether the config points at a SQLite database.
func (c *Config) IsSQLite() bool {
	return c.SQLitePath != "" && c.DatabaseURL == ""
}

// LedgersPerDuration converts a duration to an approximate ledger count using
// the configured close time. The result is labelled as an estimate in all
// user-visible output.
func (c *Config) LedgersPerDuration(d time.Duration) int64 {
	if c.LedgerCloseSeconds <= 0 {
		return 0
	}
	return int64(d.Seconds()) / int64(c.LedgerCloseSeconds)
}
