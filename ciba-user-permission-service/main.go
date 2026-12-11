// Command ciba-user-permission-service loads the configuration, wires the packages and runs the
// HTTP and the gRPC server until SIGINT or SIGTERM.
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"google.golang.org/grpc"

	permissionv1 "ciba-protobuf/gen/go/ciba/permission/v1"

	"ciba-user-permission-service/internal/actuator"
	"ciba-user-permission-service/internal/cache"
	"ciba-user-permission-service/internal/config"
	"ciba-user-permission-service/internal/permissions"
	"ciba-user-permission-service/internal/server"
)

// @title			ciba-user-permission-service
// @version		1.0
// @description	Health of the service. The permissions are served over gRPC, not over HTTP.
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

	valkeyCache, err := cache.NewValkey(ctx, cfg.ValkeyAddr, cfg.CacheTimeout)
	if err != nil {
		return err
	}
	defer valkeyCache.Close()

	store := permissions.NewCachedStore(permissions.NewMemoryStore(), valkeyCache, registry)

	permissionServer := permissions.NewGRPCServer(permissions.NewService(store))
	httpServer := server.New(cfg.Port, registry, actuator.NewHandler(actuator.NewHealthService()))
	grpcServer := server.NewGRPCServer(
		cfg.GRPCPort,
		registry,
		func(registrar grpc.ServiceRegistrar) {
			permissionv1.RegisterPermissionServiceServer(registrar, permissionServer)
		},
	)
	if err := runAll(ctx, httpServer.Run, grpcServer.Run); err != nil {
		return err
	}

	slog.Info("service stopped")
	return nil
}

// runAll runs every function until ctx is done. If one returns an error, the others are stopped
// too; runAll waits for all of them and returns the first error.
func runAll(ctx context.Context, runs ...func(context.Context) error) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	errs := make(chan error, len(runs))
	for _, run := range runs {
		go func() { errs <- run(ctx) }()
	}
	var first error
	for range runs {
		if err := <-errs; err != nil && first == nil {
			first = err
			cancel()
		}
	}
	return first
}
