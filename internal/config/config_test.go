package config

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoad_defaults(t *testing.T) {
	t.Setenv("NETWORK", "testnet")
	t.Setenv("RPC_URL", "https://soroban-testnet.stellar.org")
	t.Setenv("SQLITE_PATH", "./test.db")

	cfg, err := Load()
	require.NoError(t, err)

	assert.Equal(t, NetworkTestnet, cfg.Network)
	assert.Equal(t, 5, cfg.LedgerCloseSeconds)
	assert.Equal(t, 5*time.Second, cfg.LedgerCloseDuration)
	assert.Equal(t, 500, cfg.APIPageSizeMax)
	assert.Equal(t, 200, cfg.ReconcileSampleSize)
}

func TestLoad_watchContracts(t *testing.T) {
	t.Setenv("NETWORK", "testnet")
	t.Setenv("RPC_URL", "https://soroban-testnet.stellar.org")
	t.Setenv("SQLITE_PATH", "./test.db")
	t.Setenv("WATCH_CONTRACTS", "CABC, CDEF ,CGHI")

	cfg, err := Load()
	require.NoError(t, err)

	assert.Equal(t, []string{"CABC", "CDEF", "CGHI"}, cfg.WatchContracts)
}

func TestLoad_invalidNetwork(t *testing.T) {
	t.Setenv("NETWORK", "localnet")
	t.Setenv("RPC_URL", "http://localhost:8000")
	t.Setenv("SQLITE_PATH", "./test.db")

	_, err := Load()
	assert.ErrorContains(t, err, "NETWORK")
}

func TestLoad_missingDatabase(t *testing.T) {
	t.Setenv("NETWORK", "testnet")
	t.Setenv("RPC_URL", "https://soroban-testnet.stellar.org")
	t.Setenv("DATABASE_URL", "")
	t.Setenv("SQLITE_PATH", "")

	_, err := Load()
	assert.ErrorContains(t, err, "DATABASE_URL")
}

func TestLoad_reconcileSampleSizeLimit(t *testing.T) {
	t.Setenv("NETWORK", "testnet")
	t.Setenv("RPC_URL", "https://soroban-testnet.stellar.org")
	t.Setenv("SQLITE_PATH", "./test.db")
	t.Setenv("RECONCILE_SAMPLE_SIZE", "201")

	_, err := Load()
	assert.ErrorContains(t, err, "RECONCILE_SAMPLE_SIZE")
}

func TestConfig_LedgersPerDuration(t *testing.T) {
	cfg := &Config{LedgerCloseSeconds: 5}

	// 1 day = 86400 seconds / 5 = 17280 ledgers
	assert.Equal(t, int64(17280), cfg.LedgersPerDuration(24*time.Hour))

	// 14 days
	assert.Equal(t, int64(241920), cfg.LedgersPerDuration(14*24*time.Hour))
}

func TestConfig_IsPostgres_IsSQLite(t *testing.T) {
	pgCfg := &Config{DatabaseURL: "postgres://localhost/db"}
	assert.True(t, pgCfg.IsPostgres())
	assert.False(t, pgCfg.IsSQLite())

	sqliteCfg := &Config{SQLitePath: "./statemap.db"}
	assert.False(t, sqliteCfg.IsPostgres())
	assert.True(t, sqliteCfg.IsSQLite())
}
