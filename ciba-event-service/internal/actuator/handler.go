package actuator

import (
	"context"
	"net/http"

	"ciba-event-service/internal/web"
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

// Health godoc
//
//	@Summary	Health of the service
//	@Tags		actuator
//	@Produce	json
//	@Success	200	{object}	HealthResponse	"the service is up"
//	@Failure	503	{object}	HealthResponse	"NATS is not connected or the database does not answer"
//	@Router		/healthz [get]
func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	status := h.health.Check(r.Context())
	code := http.StatusOK
	if status != StatusUp {
		code = http.StatusServiceUnavailable
	}
	web.WriteJSON(w, r, code, HealthResponse{Status: status})
}
