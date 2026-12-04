package server

import (
	"context"

	"ciba-event-service/internal/api"
	"ciba-event-service/internal/health"
)

// GetHealth answers 200 while the service is up and 503 otherwise.
func (h *apiHandler) GetHealth(ctx context.Context, _ api.GetHealthRequestObject) (api.GetHealthResponseObject, error) {
	if h.healthChecker.Check(ctx) == health.StatusUp {
		return api.GetHealth200JSONResponse{Status: api.UP}, nil
	}
	return api.GetHealth503JSONResponse{Status: api.DOWN}, nil
}
