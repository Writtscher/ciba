package events

import (
	"fmt"
	"maps"
	"reflect"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"ciba-event-service/internal/store"
)

// openStore starts Postgres, migrates it and returns the opened store. The test is skipped
// without Docker.
func openStore(t *testing.T) *store.Store {
	t.Helper()
	testcontainers.SkipIfProviderIsNotHealthy(t)
	ctx := t.Context()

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

	s, err := store.Open(ctx, url)
	if err != nil {
		t.Fatalf("store.Open() error = %v", err)
	}
	t.Cleanup(s.Close)
	return s
}

// storedEvent is a row of user_event; nullable columns are pointers.
type storedEvent struct {
	ID        string
	Time      *time.Time
	Type      string
	RealmID   *string
	RealmName *string
	ClientID  *string
	UserID    *string
	SessionID *string
	IPAddress *string
	Error     *string
	Details   map[string]string
}

func readStoredEvent(t *testing.T, s *store.Store, id string) storedEvent {
	t.Helper()
	var row storedEvent
	err := s.Pool().QueryRow(t.Context(), `
		SELECT id, time, type, realm_id, realm_name, client_id, user_id, session_id, ip_address, error, details
		FROM user_event WHERE id = $1`, id).
		Scan(&row.ID, &row.Time, &row.Type, &row.RealmID, &row.RealmName, &row.ClientID,
			&row.UserID, &row.SessionID, &row.IPAddress, &row.Error, &row.Details)
	if err != nil {
		t.Fatalf("read stored event %s: %v", id, err)
	}
	return row
}

func TestStoreSaveStoresAllFields(t *testing.T) {
	t.Parallel()
	// given
	s := openStore(t)
	event := UserEvent{
		ID:        "1",
		Time:      1700000000123,
		Type:      "LOGIN_ERROR",
		RealmID:   "realm-1",
		RealmName: "ciba",
		ClientID:  "ciba-dashboard",
		UserID:    "user-1",
		SessionID: "session-1",
		IPAddress: "127.0.0.1",
		Error:     "invalid_user_credentials",
		Details:   map[string]string{"username": "max.mustermann", "auth_method": "openid-connect"},
	}

	// when
	err := NewStore(s).Save(t.Context(), event)

	// then
	if err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	row := readStoredEvent(t, s, event.ID)
	if row.Time == nil || !row.Time.Equal(time.UnixMilli(event.Time)) {
		t.Fatalf("time = %v, want %v", row.Time, time.UnixMilli(event.Time))
	}
	columns := map[string]struct {
		got  *string
		want string
	}{
		"realm_id":   {row.RealmID, event.RealmID},
		"realm_name": {row.RealmName, event.RealmName},
		"client_id":  {row.ClientID, event.ClientID},
		"user_id":    {row.UserID, event.UserID},
		"session_id": {row.SessionID, event.SessionID},
		"ip_address": {row.IPAddress, event.IPAddress},
		"error":      {row.Error, event.Error},
	}
	for column, value := range columns {
		if value.got == nil || *value.got != value.want {
			t.Errorf("%s = %s, want %q", column, describe(value.got), value.want)
		}
	}
	if row.Type != event.Type {
		t.Errorf("type = %q, want %q", row.Type, event.Type)
	}
	if !maps.Equal(row.Details, event.Details) {
		t.Errorf("details = %v, want %v", row.Details, event.Details)
	}
}

func TestStoreSaveStoresMissingFieldsAsNull(t *testing.T) {
	t.Parallel()
	// given
	s := openStore(t)
	event := UserEvent{ID: "1", Type: "LOGOUT"}

	// when
	err := NewStore(s).Save(t.Context(), event)

	// then
	if err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	row := readStoredEvent(t, s, event.ID)
	if row.Time != nil {
		t.Errorf("time = %v, want NULL", row.Time)
	}
	columns := map[string]*string{
		"realm_id":   row.RealmID,
		"realm_name": row.RealmName,
		"client_id":  row.ClientID,
		"user_id":    row.UserID,
		"session_id": row.SessionID,
		"ip_address": row.IPAddress,
		"error":      row.Error,
	}
	for column, value := range columns {
		if value != nil {
			t.Errorf("%s = %s, want NULL", column, describe(value))
		}
	}
	if row.Details != nil {
		t.Errorf("details = %v, want NULL", row.Details)
	}
}

func TestStoreSaveIgnoresRedeliveredEvent(t *testing.T) {
	t.Parallel()
	// given
	s := openStore(t)
	eventStore := NewStore(s)
	ctx := t.Context()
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
	if count != 1 {
		t.Errorf("count = %d, want 1", count)
	}
	if eventType != "LOGIN" {
		t.Errorf("type = %q, want LOGIN", eventType)
	}
}

func describe(value *string) string {
	if value == nil {
		return "NULL"
	}
	return fmt.Sprintf("%q", *value)
}

func TestStoreFindSince(t *testing.T) {
	t.Parallel()
	// given
	s := openStore(t)
	eventStore := NewStore(s)
	ctx := t.Context()
	now := time.Now()
	daysAgo := func(days int) int64 { return now.Add(-time.Duration(days) * 24 * time.Hour).UnixMilli() }
	stored := []UserEvent{
		{ID: "ciba-3d", Time: daysAgo(3), Type: "LOGIN", RealmName: "ciba", UserID: "user-1"},
		{ID: "ciba-1d", Time: daysAgo(1), Type: "LOGOUT", RealmName: "ciba"},
		{ID: "ciba-10d", Time: daysAgo(10), Type: "LOGIN", RealmName: "ciba"},
		{ID: "other-1d", Time: daysAgo(1), Type: "LOGIN", RealmName: "other"},
		{ID: "ciba-no-time", Type: "LOGIN", RealmName: "ciba"},
	}
	for _, event := range stored {
		if err := eventStore.Save(ctx, event); err != nil {
			t.Fatalf("Save(%s) error = %v", event.ID, err)
		}
	}

	// when
	found, err := eventStore.FindSince(ctx, "ciba", now.Add(-7*24*time.Hour))

	// then
	if err != nil {
		t.Fatalf("FindSince() error = %v", err)
	}
	want := []UserEvent{stored[1], stored[0]}
	if len(found) != len(want) {
		t.Fatalf("found %d events %+v, want %d", len(found), found, len(want))
	}
	for i := range want {
		if !reflect.DeepEqual(found[i], want[i]) {
			t.Errorf("found[%d] = %+v, want %+v", i, found[i], want[i])
		}
	}
}

func TestStoreFindSinceReadsAllFields(t *testing.T) {
	t.Parallel()
	// given
	s := openStore(t)
	eventStore := NewStore(s)
	ctx := t.Context()
	event := UserEvent{
		ID: "1", Time: time.Now().UnixMilli(), Type: "LOGIN_ERROR", RealmID: "realm-1", RealmName: "ciba",
		ClientID: "ciba-dashboard", UserID: "user-1", SessionID: "session-1", IPAddress: "127.0.0.1",
		Error: "invalid_user_credentials", Details: map[string]string{"username": "max.mustermann"},
	}
	if err := eventStore.Save(ctx, event); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	// when
	found, err := eventStore.FindSince(ctx, "ciba", time.Now().Add(-time.Hour))

	// then
	if err != nil {
		t.Fatalf("FindSince() error = %v", err)
	}
	if len(found) != 1 {
		t.Fatalf("found %d events %+v, want 1", len(found), found)
	}
	if !reflect.DeepEqual(found[0], event) {
		t.Errorf("found[0] = %+v, want %+v", found[0], event)
	}
}
