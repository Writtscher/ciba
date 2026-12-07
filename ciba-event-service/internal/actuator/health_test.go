package actuator

import (
	"context"
	"testing"
)

type stubContributor bool

func (c stubContributor) IsHealthy(context.Context) bool {
	return bool(c)
}

func TestHealthServiceCheck(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name         string
		contributors []Contributor
		want         Status
	}{
		{"no contributors", nil, StatusUp},
		{"all healthy", []Contributor{stubContributor(true), stubContributor(true)}, StatusUp},
		{"one unhealthy", []Contributor{stubContributor(true), stubContributor(false)}, StatusDown},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			// given
			service := NewHealthService(tt.contributors...)

			// when
			status := service.Check(t.Context())

			// then
			if status != tt.want {
				t.Errorf("status = %q, want %q", status, tt.want)
			}
		})
	}
}
