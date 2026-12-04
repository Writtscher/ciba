package store_test

import (
	"context"
	"testing"

	"ciba-event-service/internal/store/storetest"
)

func TestOpenMigrates(t *testing.T) {
	// given
	s := storetest.Open(t)

	// when
	var version int
	var dirty bool
	err := s.Pool().QueryRow(context.Background(), `SELECT version, dirty FROM schema_migrations`).Scan(&version, &dirty)

	// then
	if err != nil {
		t.Fatalf("read migration version: %v", err)
	}
	if version != 1 || dirty {
		t.Fatalf("version = %d, dirty = %v, want 1, false", version, dirty)
	}
}

func TestIsHealthy(t *testing.T) {
	// given
	s := storetest.Open(t)

	// when / then
	if !s.IsHealthy() {
		t.Fatal("IsHealthy() = false, want true")
	}
}
