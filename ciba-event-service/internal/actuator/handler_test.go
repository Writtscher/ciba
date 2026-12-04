package actuator

import (
	"context"
	"reflect"
	"testing"

	"ciba-event-service/internal/api"
)

type stubHealthChecker Status

func (s stubHealthChecker) Check(context.Context) Status {
	return Status(s)
}

func TestGetHealth(t *testing.T) {
	tests := []struct {
		name   string
		status Status
		want   api.GetHealthResponseObject
	}{
		{"up", StatusUp, api.GetHealth200JSONResponse{Status: api.UP}},
		{"down", StatusDown, api.GetHealth503JSONResponse{Status: api.DOWN}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// given
			handler := &Handler{health: stubHealthChecker(tt.status)}

			// when
			response, err := handler.GetHealth(context.Background(), api.GetHealthRequestObject{})

			// then
			if err != nil {
				t.Fatalf("GetHealth() error = %v", err)
			}
			if !reflect.DeepEqual(response, tt.want) {
				t.Fatalf("response = %#v, want %#v", response, tt.want)
			}
		})
	}
}
