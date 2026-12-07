package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"

	"github.com/statemap/statemap/internal/api"
	"github.com/statemap/statemap/internal/rpc"
	"github.com/statemap/statemap/internal/store"
)

func serveCmd() *cobra.Command {
	var addr string

	cmd := &cobra.Command{
		Use:   "serve",
		Short: "Start the StateMap REST API server",
		Long: `Serve starts the StateMap HTTP API on the configured address.

All endpoints are under /v1. The server is stateless; it reads from the store
populated by the ingester daemon (statemap-ingester).

Examples:
  statemap serve
  statemap serve --addr 127.0.0.1:9090`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if addr != "" {
				cfg.APIAddr = addr
			}
			return runServe()
		},
	}

	cmd.Flags().StringVar(&addr, "addr", "", "listen address (overrides API_ADDR env var)")
	return cmd
}

func runServe() error {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	s, err := store.Open(ctx, cfg)
	if err != nil {
		return fmt.Errorf("serve: open store: %w", err)
	}
	defer s.Close()

	client := rpc.NewClient(cfg.RPCURL)

	apiCfg := api.DefaultConfig()
	apiCfg.Addr = cfg.APIAddr
	apiCfg.PageSizeMax = cfg.APIPageSizeMax
	apiCfg.Network = string(cfg.Network)

	srv := api.New(apiCfg, s, client, log)

	errCh := make(chan error, 1)
	go func() {
		errCh <- srv.ListenAndServe()
	}()

	select {
	case <-ctx.Done():
		log.Info().Msg("shutting down API server")
		return srv.Close()
	case err := <-errCh:
		return fmt.Errorf("serve: server error: %w", err)
	}
}
