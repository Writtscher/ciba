package actuator

import (
	"context"
	"net/http"

	"ciba-user-permission-service/internal/web"
)

// healthChecker is the part of HealthService the handler needs.
type healthChecker interface {
	Check(ctx context.Context) Status
}

// HealthResponse is the body of /healthz.
type HealthResponse struct {
	Status Status `json:"status" example:"UP"`
}

// Handler serves the health of the service over HTTP.
type Handler struct {
	health healthChecker
}

// NewHandler returns a Handler that reports the status of health.
func NewHandler(health *HealthService) *Handler {
	return &Handler{health: health}
}

// Health answers with the status of the service: 200 if it is up, 503 otherwise.
func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	status := h.health.Check(r.Context())
	code := http.StatusOK
	if status != StatusUp {
		code = http.StatusServiceUnavailable
	}
	web.WriteJSON(w, r, code, HealthResponse{Status: status})
}
