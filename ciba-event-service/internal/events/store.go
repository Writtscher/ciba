package events

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"ciba-event-service/internal/store"
)

const insertUserEvent = `
INSERT INTO user_event (id, time, type, realm_id, realm_name, client_id, user_id, session_id, ip_address, error, details)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
ON CONFLICT (id) DO NOTHING`

const selectUserEventsSince = `
SELECT id, time, type, realm_id, realm_name, client_id, user_id, session_id, ip_address, error, details
FROM user_event
WHERE realm_name = $1 AND time >= $2
ORDER BY time DESC, id
LIMIT $3`

// MaxFoundEvents limits the events FindSince returns.
const MaxFoundEvents = 1000

// Store is the repository of the user events in the table user_event.
type Store struct {
	store *store.Store
}

// NewStore returns a Store on the database of store.
func NewStore(store *store.Store) *Store {
	return &Store{store: store}
}

// Save stores a user event. An event that is already stored is left unchanged, so a redelivered
// event is not stored twice.
func (s *Store) Save(ctx context.Context, event UserEvent) error {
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

// FindSince returns the user events of a realm whose event time is at or after since, newest
// first, at most MaxFoundEvents.
func (s *Store) FindSince(ctx context.Context, realm string, since time.Time) ([]UserEvent, error) {
	rows, err := s.store.Pool().Query(ctx, selectUserEventsSince, realm, since, MaxFoundEvents)
	if err != nil {
		return nil, fmt.Errorf("select user events of realm %s: %w", realm, err)
	}
	found, err := pgx.CollectRows(rows, scanUserEvent)
	if err != nil {
		return nil, fmt.Errorf("read user events of realm %s: %w", realm, err)
	}
	return found, nil
}

func scanUserEvent(row pgx.CollectableRow) (UserEvent, error) {
	var (
		event                                                                  UserEvent
		eventTime                                                              *time.Time
		realmID, realmName, clientID, userID, sessionID, ipAddress, eventError *string
	)
	err := row.Scan(&event.ID, &eventTime, &event.Type, &realmID, &realmName, &clientID,
		&userID, &sessionID, &ipAddress, &eventError, &event.Details)
	if err != nil {
		return UserEvent{}, err
	}
	if eventTime != nil {
		event.Time = eventTime.UnixMilli()
	}
	event.RealmID = valueOrEmpty(realmID)
	event.RealmName = valueOrEmpty(realmName)
	event.ClientID = valueOrEmpty(clientID)
	event.UserID = valueOrEmpty(userID)
	event.SessionID = valueOrEmpty(sessionID)
	event.IPAddress = valueOrEmpty(ipAddress)
	event.Error = valueOrEmpty(eventError)
	return event, nil
}

func valueOrEmpty(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func nullIfEmpty(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}
