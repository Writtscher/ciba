package actuator

import (
	"context"

	"ciba-event-service/internal/api"
)

// healthChecker is the part of HealthService the handler needs.
type healthChecker interface {
	Check(ctx context.Context) Status
}

// Handler implements the operations of api/openapi.yaml on the health of the service.
type Handler struct {
	health healthChecker
}

func NewHandler(health *HealthService) *Handler {
	return &Handler{health: health}
}

// GetHealth answers 200 while the service is up and 503 otherwise.
func (h *Handler) GetHealth(ctx context.Context, _ api.GetHealthRequestObject) (api.GetHealthResponseObject, error) {
	if h.health.Check(ctx) == StatusUp {
		return api.GetHealth200JSONResponse{Status: api.UP}, nil
	}
	return api.GetHealth503JSONResponse{Status: api.DOWN}, nil
}
