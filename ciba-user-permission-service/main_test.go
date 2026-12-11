package main

import (
	"context"
	"errors"
	"testing"
)

func TestRunAllStopsTheOthersWhenOneFails(t *testing.T) {
	t.Parallel()
	// given
	boom := errors.New("boom")
	failing := func(context.Context) error { return boom }
	waiting := func(ctx context.Context) error {
		<-ctx.Done()
		return nil
	}

	// when
	err := runAll(t.Context(), waiting, failing)

	// then
	if !errors.Is(err, boom) {
		t.Fatalf("runAll() error = %v, want %v", err, boom)
	}
}

func TestRunAllReturnsNilWhenContextIsDone(t *testing.T) {
	t.Parallel()
	// given
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	waiting := func(ctx context.Context) error {
		<-ctx.Done()
		return nil
	}

	// when
	err := runAll(ctx, waiting, waiting)

	// then
	if err != nil {
		t.Fatalf("runAll() error = %v, want nil", err)
	}
}
