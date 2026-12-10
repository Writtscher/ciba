// Command ciba-user-permission-service loads the configuration, wires the packages and runs the
// HTTP server until SIGINT or SIGTERM.
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"

	"ciba-user-permission-service/internal/actuator"
	"ciba-user-permission-service/internal/cache"
	"ciba-user-permission-service/internal/config"
	"ciba-user-permission-service/internal/permissions"
	"ciba-user-permission-service/internal/server"
)

// @title			ciba-user-permission-service
// @version		1.0
// @description	Permissions of users.
// @BasePath		/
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
	slog.Info("service starting")

	registry := prometheus.NewRegistry()
	registry.MustRegister(
		collectors.NewGoCollector(),
		collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),
	)

	valkeyCache := cache.NewValkey(cfg.ValkeyAddr, cfg.CacheTimeout)
	defer valkeyCache.Close()
	store := permissions.NewCachedStore(permissions.NewStaticStore(), valkeyCache, registry)
	permissionService := permissions.NewService(store)

	srv := server.New(
		cfg.Port,
		registry,
		actuator.NewHandler(actuator.NewHealthService()),
		permissions.NewHandler(permissionService),
	)
	if err := srv.Run(ctx); err != nil {
		return err
	}

	slog.Info("service stopped")
	return nil
}
