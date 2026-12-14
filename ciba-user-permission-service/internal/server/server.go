// Package server holds the HTTP and the gRPC server of the service. The HTTP server routes to the
// handlers of the packages, which it knows only by the small interfaces it defines itself; the
// gRPC server serves the services registered on it.
package server

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

const (
	readHeaderTimeout = 5 * time.Second
	shutdownTimeout   = 10 * time.Second
)

// HealthAPI is the part of the HTTP API the package actuator serves.
type HealthAPI interface {
	Health(w http.ResponseWriter, r *http.Request)
}

// Server serves the HTTP API of the service.
type Server struct {
	server *http.Server
}

// New returns a Server on port that routes to healthAPI and serves the metrics of registry at
// /metrics. It registers its own HTTP metrics in registry.
func New(port string, registry *prometheus.Registry, healthAPI HealthAPI) *Server {
	metrics := newHTTPMetrics(registry)
	router := newRouter(healthAPI, promhttp.HandlerFor(registry, promhttp.HandlerOpts{}))
	return &Server{
		server: &http.Server{
			Addr:              net.JoinHostPort("", port),
			Handler:           metrics.instrument(recoverPanics(router, metrics.panics)),
			ReadHeaderTimeout: readHeaderTimeout,
		},
	}
}

// Run binds the port, serves until ctx is done, then lets running requests finish for up to
// shutdownTimeout. It returns at once with an error if the port cannot be bound.
func (s *Server) Run(ctx context.Context) error {
	listener, err := net.Listen("tcp", s.server.Addr)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", s.server.Addr, err)
	}
	// Logged after binding, so the line only appears when the server really accepts requests.
	slog.Info("http server started", "addr", listener.Addr().String())

	serveErr := make(chan error, 1)
	go func() {
		serveErr <- s.server.Serve(listener)
	}()

	select {
	case err := <-serveErr:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
	}

	slog.Info("http server shutting down")
	// ctx is already done, so the shutdown needs its own deadline.
	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownTimeout)
	defer cancel()
	return s.server.Shutdown(shutdownCtx)
}

// newRouter serves the health and the metrics at /metrics.
func newRouter(healthAPI HealthAPI, metrics http.Handler) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", healthAPI.Health)
	mux.Handle("GET /metrics", metrics)
	return mux
}
