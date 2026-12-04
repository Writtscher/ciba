package server

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"ciba-event-service/internal/health"
)

type healthResponse struct {
	Status health.Status `json:"status"`
}

// healthHandler answers 200 while the service is up and 503 otherwise.
func healthHandler(healthChecker HealthChecker) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		status := healthChecker.Check(r.Context())

		code := http.StatusOK
		if status != health.StatusUp {
			code = http.StatusServiceUnavailable
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		if err := json.NewEncoder(w).Encode(healthResponse{Status: status}); err != nil {
			slog.WarnContext(r.Context(), "health response not written", "error", err)
		}
	}
}
