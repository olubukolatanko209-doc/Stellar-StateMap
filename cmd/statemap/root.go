package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/rs/zerolog"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"

	"github.com/statemap/statemap/internal/config"
)

var (
	cfgFile string
	log     zerolog.Logger
	cfg     *config.Config
)

func rootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:   "statemap",
		Short: "StateMap — complete inventory of Soroban contract storage",
		Long: `StateMap indexes Stellar ledger metadata to answer the question
Stellar RPC cannot: what storage entries does this contract have,
and when does each one expire?

Use --help on any subcommand for details.`,
		Version:       version,
		SilenceUsage:  true,
		SilenceErrors: true,
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			return initConfig()
		},
	}

	root.PersistentFlags().StringVar(&cfgFile, "config", "", "path to .env config file (default: .env in working dir)")
	root.PersistentFlags().StringP("network", "n", "testnet", "Stellar network: mainnet|testnet")
	root.PersistentFlags().String("rpc-url", "", "Stellar RPC endpoint URL")
	root.PersistentFlags().String("db", "", "Postgres DSN or SQLite file path")
	root.PersistentFlags().String("log-level", "info", "log level: debug|info|warn|error")
	root.PersistentFlags().String("log-format", "text", "log format: text|json")

	_ = viper.BindPFlag("NETWORK", root.PersistentFlags().Lookup("network"))
	_ = viper.BindPFlag("RPC_URL", root.PersistentFlags().Lookup("rpc-url"))
	_ = viper.BindPFlag("LOG_LEVEL", root.PersistentFlags().Lookup("log-level"))
	_ = viper.BindPFlag("LOG_FORMAT", root.PersistentFlags().Lookup("log-format"))

	root.AddCommand(
		inventoryCmd(),
		expiringCmd(),
		exportCmd(),
		verifyCmd(),
		fixtureCmd(),
		serveCmd(),
		contractsCmd(),
		summaryCmd(),
		historyCmd(),
		wasmCmd(),
		doctorCmd(),
		cleanupCmd(),
	)
	return root
}

// initConfig loads the .env file (if present) and initialises the global cfg.
func initConfig() error {
	if cfgFile != "" {
		viper.SetConfigFile(cfgFile)
		if err := viper.ReadInConfig(); err != nil {
			return fmt.Errorf("config: read file %s: %w", cfgFile, err)
		}
	} else {
		// Auto-load .env from the working directory, ignore if missing.
		viper.SetConfigName(".env")
		viper.SetConfigType("env")
		viper.AddConfigPath(".")
		_ = viper.ReadInConfig()
	}

	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	viper.AutomaticEnv()

	var err error
	cfg, err = config.Load()
	if err != nil {
		// Swallow non-fatal missing-db error when just running --help or version.
		return fmt.Errorf("config: %w", err)
	}

	// Initialise logger.
	level, _ := zerolog.ParseLevel(cfg.LogLevel)
	if cfg.LogFormat == config.LogFormatJSON {
		log = zerolog.New(os.Stdout).Level(level).With().Timestamp().Logger()
	} else {
		log = zerolog.New(zerolog.NewConsoleWriter()).Level(level).With().Timestamp().Logger()
	}
	return nil
}
