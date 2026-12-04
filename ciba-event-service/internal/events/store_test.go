package events

import (
	"context"
	"testing"
	"time"

	"ciba-event-service/internal/store/storetest"
)

func TestEventStoreSave(t *testing.T) {
	// given
	s := storetest.Open(t)
	eventStore := NewEventStore(s)
	ctx := context.Background()
	event := UserEvent{
		ID:        "1",
		Time:      1700000000000,
		Type:      "LOGIN",
		RealmName: "ciba",
		UserID:    "user-1",
		Details:   map[string]string{"username": "max.mustermann"},
	}

	// when
	err := eventStore.Save(ctx, event)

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
	row := s.Pool().QueryRow(ctx,
		`SELECT type, time, client_id, details->>'username' FROM user_event WHERE id = $1`, event.ID)
	if err := row.Scan(&eventType, &eventTime, &clientID, &username); err != nil {
		t.Fatalf("read stored event: %v", err)
	}
	if eventType != "LOGIN" || !eventTime.Equal(time.UnixMilli(event.Time)) || clientID != nil || username != "max.mustermann" {
		t.Fatalf("stored type=%s time=%v clientId=%v username=%s", eventType, eventTime, clientID, username)
	}
}

func TestEventStoreSaveIgnoresRedeliveredEvent(t *testing.T) {
	// given
	s := storetest.Open(t)
	eventStore := NewEventStore(s)
	ctx := context.Background()
	if err := eventStore.Save(ctx, UserEvent{ID: "1", Type: "LOGIN"}); err != nil {
		t.Fatalf("first Save() error = %v", err)
	}

	// when
	err := eventStore.Save(ctx, UserEvent{ID: "1", Type: "LOGOUT"})

	// then
	if err != nil {
		t.Fatalf("second Save() error = %v", err)
	}
	var count int
	var eventType string
	if err := s.Pool().QueryRow(ctx, `SELECT count(*), min(type) FROM user_event`).Scan(&count, &eventType); err != nil {
		t.Fatalf("count events: %v", err)
	}
	if count != 1 || eventType != "LOGIN" {
		t.Fatalf("count = %d, type = %s, want 1 LOGIN", count, eventType)
	}
}
