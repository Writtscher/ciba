package actuator

import (
	"context"
	"testing"
)

type stubContributor bool

func (c stubContributor) IsHealthy() bool {
	return bool(c)
}

func TestHealthServiceCheck(t *testing.T) {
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
			// given
			service := NewHealthService(tt.contributors...)

			// when
			status := service.Check(context.Background())

			// then
			if status != tt.want {
				t.Fatalf("status = %q, want %q", status, tt.want)
			}
		})
	}
}
