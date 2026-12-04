// Command ciba-event-service loads the configuration, wires the packages and runs the HTTP server
// until SIGINT or SIGTERM.
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"ciba-event-service/internal/config"
	"ciba-event-service/internal/health"
	"ciba-event-service/internal/server"
)

func main() {
	if err := run(); err != nil {
		slog.Error("service stopped with error", "error", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg := config.Load()
	slog.Info("service starting", "port", cfg.Port)

	srv := server.New(cfg.Port, health.NewService())
	if err := srv.Run(ctx); err != nil {
		return err
	}

	slog.Info("service stopped")
	return nil
}
