package health

import (
	"context"
	"testing"
)

func TestServiceCheckReturnsUp(t *testing.T) {
	// given
	service := NewService()

	// when
	status := service.Check(context.Background())

	// then
	if status != StatusUp {
		t.Fatalf("status = %q, want %q", status, StatusUp)
	}
}
