// Package server is the HTTP server of the service. It serves the API of api/openapi.yaml through
// the handlers of the packages, which it knows only by the small interfaces it defines itself.
package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"time"

	"ciba-event-service/internal/api"
)

const (
	readHeaderTimeout = 5 * time.Second
	shutdownTimeout   = 10 * time.Second
)

// ActuatorAPI is the part of api.StrictServerInterface the package actuator implements.
type ActuatorAPI interface {
	GetHealth(ctx context.Context, request api.GetHealthRequestObject) (api.GetHealthResponseObject, error)
}

// EventsAPI is the part of api.StrictServerInterface the package events implements.
type EventsAPI interface {
	ListEvents(ctx context.Context, request api.ListEventsRequestObject) (api.ListEventsResponseObject, error)
}

// apiHandler puts the handlers of the packages together into one api.StrictServerInterface.
type apiHandler struct {
	ActuatorAPI
	EventsAPI
}

type Server struct {
	server *http.Server
}

func New(port string, actuatorAPI ActuatorAPI, eventsAPI EventsAPI) *Server {
	return &Server{
		server: &http.Server{
			Addr:              net.JoinHostPort("", port),
			Handler:           newRouter(&apiHandler{ActuatorAPI: actuatorAPI, EventsAPI: eventsAPI}),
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

// newRouter serves the routes of api/openapi.yaml. Invalid parameters are answered with 400 and
// an api.Error, like the handlers' own checks.
func newRouter(handler api.StrictServerInterface) http.Handler {
	strict := api.NewStrictHandlerWithOptions(handler, nil, api.StrictHTTPServerOptions{
		RequestErrorHandlerFunc:  writeError(http.StatusBadRequest),
		ResponseErrorHandlerFunc: writeError(http.StatusInternalServerError),
	})
	return api.HandlerWithOptions(strict, api.StdHTTPServerOptions{
		ErrorHandlerFunc: writeError(http.StatusBadRequest),
	})
}

func writeError(code int) func(http.ResponseWriter, *http.Request, error) {
	return func(w http.ResponseWriter, r *http.Request, err error) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		if err := json.NewEncoder(w).Encode(api.Error{Message: err.Error()}); err != nil {
			slog.WarnContext(r.Context(), "error response not written", "error", err)
		}
	}
}
