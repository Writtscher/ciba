package events

import (
	"context"
	"fmt"
	"time"

	"ciba-event-service/internal/store"
)

const insertUserEvent = `
INSERT INTO user_event (id, time, type, realm_id, realm_name, client_id, user_id, session_id, ip_address, error, details)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
ON CONFLICT (id) DO NOTHING`

// EventStore is the repository of the user events in the table user_event.
type EventStore struct {
	store *store.Store
}

func NewEventStore(store *store.Store) *EventStore {
	return &EventStore{store: store}
}

// Save stores a user event. An event that is already stored is left unchanged, so a redelivered
// event is not stored twice.
func (s *EventStore) Save(ctx context.Context, event UserEvent) error {
	var eventTime *time.Time
	if event.Time != 0 {
		t := time.UnixMilli(event.Time).UTC()
		eventTime = &t
	}
	var details map[string]string
	if len(event.Details) > 0 {
		details = event.Details
	}

	_, err := s.store.Pool().Exec(ctx, insertUserEvent,
		event.ID, eventTime, event.Type,
		nullIfEmpty(event.RealmID), nullIfEmpty(event.RealmName), nullIfEmpty(event.ClientID),
		nullIfEmpty(event.UserID), nullIfEmpty(event.SessionID), nullIfEmpty(event.IPAddress),
		nullIfEmpty(event.Error), details,
	)
	if err != nil {
		return fmt.Errorf("insert user event %s: %w", event.ID, err)
	}
	return nil
}

func nullIfEmpty(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}
