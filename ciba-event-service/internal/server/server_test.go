package server

import (
	"context"
	"net"
	"testing"
	"time"

	"ciba-event-service/internal/health"
)

func TestRunReturnsErrorWhenPortIsInUse(t *testing.T) {
	// given
	listener, err := net.Listen("tcp", ":0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	_, port, _ := net.SplitHostPort(listener.Addr().String())
	srv := New(port, stubHealthChecker(health.StatusUp), &stubEventFinder{})

	// when
	err = srv.Run(context.Background())

	// then
	if err == nil {
		t.Fatal("Run returned nil, want an error for a port in use")
	}
}

func TestRunStopsWhenContextIsDone(t *testing.T) {
	// given
	srv := New("0", stubHealthChecker(health.StatusUp), &stubEventFinder{})
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)

	// when
	go func() { done <- srv.Run(ctx) }()
	cancel()

	// then
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Run returned %v, want nil", err)
		}
	case <-time.After(shutdownTimeout):
		t.Fatal("Run did not return after the context was done")
	}
}
