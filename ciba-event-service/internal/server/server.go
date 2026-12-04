// Package server is the HTTP server of the service. It calls the business packages only
// through the small interfaces it defines itself.
package server

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"time"

	"ciba-event-service/internal/health"
)

const (
	readHeaderTimeout = 5 * time.Second
	shutdownTimeout   = 10 * time.Second
)

// HealthChecker reports the health of the service.
type HealthChecker interface {
	Check(ctx context.Context) health.Status
}

type Server struct {
	server *http.Server
}

func New(port string, healthChecker HealthChecker) *Server {
	return &Server{
		server: &http.Server{
			Addr:              net.JoinHostPort("", port),
			Handler:           newRouter(healthChecker),
			ReadHeaderTimeout: readHeaderTimeout,
		},
	}
}

// Run serves until ctx is done, then lets running requests finish for up to shutdownTimeout.
func (s *Server) Run(ctx context.Context) error {
	serveErr := make(chan error, 1)
	go func() {
		slog.Info("http server started", "addr", s.server.Addr)
		serveErr <- s.server.ListenAndServe()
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

func newRouter(healthChecker HealthChecker) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /healthz", healthHandler(healthChecker))
	return mux
}
