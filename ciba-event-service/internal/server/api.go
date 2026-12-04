package server

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"ciba-event-service/internal/api"
)

// newAPIRoutes registers the generated routes of api/openapi.yaml on mux. Invalid parameters
// are answered with 400 and an api.Error, like the handler's own checks.
func newAPIRoutes(mux *http.ServeMux, handler api.StrictServerInterface) {
	strict := api.NewStrictHandlerWithOptions(handler, nil, api.StrictHTTPServerOptions{
		RequestErrorHandlerFunc:  writeError(http.StatusBadRequest),
		ResponseErrorHandlerFunc: writeError(http.StatusInternalServerError),
	})
	api.HandlerWithOptions(strict, api.StdHTTPServerOptions{
		BaseRouter:       mux,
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
