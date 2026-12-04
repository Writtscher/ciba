package store

import (
	"context"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"ciba-event-service/internal/events"
)

func openTestStore(t *testing.T) *Store {
	t.Helper()
	testcontainers.SkipIfProviderIsNotHealthy(t)
	ctx := context.Background()

	container, err := postgres.Run(ctx, "postgres:17",
		postgres.WithDatabase("ciba"),
		postgres.WithUsername("events"),
		postgres.WithPassword("events"),
		postgres.BasicWaitStrategies(),
	)
	testcontainers.CleanupContainer(t, container)
	if err != nil {
		t.Fatalf("start postgres: %v", err)
	}
	url, err := container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatalf("connection string: %v", err)
	}

	store, err := Open(ctx, url)
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	t.Cleanup(store.Close)
	return store
}

func TestSave(t *testing.T) {
	// given
	store := openTestStore(t)
	ctx := context.Background()
	event := events.UserEvent{
		ID:        "1",
		Time:      1700000000000,
		Type:      "LOGIN",
		RealmName: "ciba",
		UserID:    "user-1",
		Details:   map[string]string{"username": "max.mustermann"},
	}

	// when
	err := store.Save(ctx, event)

	// then
	if err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	var (
		eventType string
		eventTime time.Time
		clientID  *string
		username  string
	)
	row := store.pool.QueryRow(ctx,
		`SELECT type, time, client_id, details->>'username' FROM user_event WHERE id = $1`, event.ID)
	if err := row.Scan(&eventType, &eventTime, &clientID, &username); err != nil {
		t.Fatalf("read stored event: %v", err)
	}
	if eventType != "LOGIN" || !eventTime.Equal(time.UnixMilli(event.Time)) || clientID != nil || username != "max.mustermann" {
		t.Fatalf("stored type=%s time=%v clientId=%v username=%s", eventType, eventTime, clientID, username)
	}
}

func TestSaveIgnoresRedeliveredEvent(t *testing.T) {
	// given
	store := openTestStore(t)
	ctx := context.Background()
	if err := store.Save(ctx, events.UserEvent{ID: "1", Type: "LOGIN"}); err != nil {
		t.Fatalf("first Save() error = %v", err)
	}

	// when
	err := store.Save(ctx, events.UserEvent{ID: "1", Type: "LOGOUT"})

	// then
	if err != nil {
		t.Fatalf("second Save() error = %v", err)
	}
	var count int
	var eventType string
	if err := store.pool.QueryRow(ctx, `SELECT count(*), min(type) FROM user_event`).Scan(&count, &eventType); err != nil {
		t.Fatalf("count events: %v", err)
	}
	if count != 1 || eventType != "LOGIN" {
		t.Fatalf("count = %d, type = %s, want 1 LOGIN", count, eventType)
	}
}

func TestIsHealthy(t *testing.T) {
	// given
	store := openTestStore(t)

	// when / then
	if !store.IsHealthy() {
		t.Fatal("IsHealthy() = false, want true")
	}
}
