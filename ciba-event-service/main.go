// Command ciba-event-service loads the configuration, migrates the database, wires the packages
// and runs the HTTP server and the NATS consumer until SIGINT or SIGTERM.
package main

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"

	"ciba-event-service/internal/actuator"
	"ciba-event-service/internal/config"
	"ciba-event-service/internal/events"
	"ciba-event-service/internal/server"
	"ciba-event-service/internal/store"
)

// @title			ciba-event-service
// @version		1.0
// @description	Keycloak user events stored by the ciba-event-service.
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

	db, err := store.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()

	registry := prometheus.NewRegistry()
	registry.MustRegister(
		collectors.NewGoCollector(),
		collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),
	)

	eventService := events.NewService(events.NewStore(db))
	consumer := events.NewConsumer(
		cfg.NATSURL,
		cfg.NATSStream,
		cfg.NATSConsumer,
		eventService,
		registry,
	)
	actuator.RegisterUpMetrics(
		registry,
		map[string]actuator.Contributor{"nats": consumer, "database": db},
	)
	srv := server.New(
		cfg.Port,
		registry,
		actuator.NewHandler(actuator.NewHealthService(consumer, db)),
		events.NewHandler(eventService),
	)

	// When one part stops, e.g. because the port is in use, stop the other one as well.
	errs := make(chan error, 2)
	go func() { errs <- srv.Run(ctx) }()
	go func() { errs <- consumer.Run(ctx) }()
	first := <-errs
	stop()
	if err := errors.Join(first, <-errs); err != nil {
		return err
	}

	slog.Info("service stopped")
	return nil
}
