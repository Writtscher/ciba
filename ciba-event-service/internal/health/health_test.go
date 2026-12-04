package health

import (
	"context"
	"testing"
)

type stubConnection bool

func (c stubConnection) IsConnected() bool {
	return bool(c)
}

func TestServiceCheck(t *testing.T) {
	tests := []struct {
		name        string
		connections []Connection
		want        Status
	}{
		{"no connections", nil, StatusUp},
		{"all connected", []Connection{stubConnection(true), stubConnection(true)}, StatusUp},
		{"one disconnected", []Connection{stubConnection(true), stubConnection(false)}, StatusDown},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// given
			service := NewService(tt.connections...)

			// when
			status := service.Check(context.Background())

			// then
			if status != tt.want {
				t.Fatalf("status = %q, want %q", status, tt.want)
			}
		})
	}
}
