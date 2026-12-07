package events

import (
	"context"
	"testing"
	"time"
)

type stubRepository struct {
	saved    []UserEvent
	gotRealm string
	gotSince time.Time
}

func (r *stubRepository) Save(_ context.Context, event UserEvent) error {
	r.saved = append(r.saved, event)
	return nil
}

func (r *stubRepository) FindSince(_ context.Context, realm string, since time.Time) ([]UserEvent, error) {
	r.gotRealm = realm
	r.gotSince = since
	return []UserEvent{{ID: "1"}}, nil
}

func TestFindUserEventsLooksBackTheGivenDays(t *testing.T) {
	t.Parallel()
	// given
	now := time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)
	repository := &stubRepository{}
	service := &Service{store: repository, now: func() time.Time { return now }}

	// when
	found, err := service.FindUserEvents(t.Context(), "ciba", 3)

	// then
	if err != nil {
		t.Fatalf("FindUserEvents() error = %v", err)
	}
	if len(found) != 1 {
		t.Errorf("found %d events, want 1", len(found))
	}
	if repository.gotRealm != "ciba" {
		t.Errorf("FindSince() realm = %q, want ciba", repository.gotRealm)
	}
	if wantSince := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC); !repository.gotSince.Equal(wantSince) {
		t.Errorf("FindSince() since = %v, want %v", repository.gotSince, wantSince)
	}
}

func TestStoreUserEventSavesTheEvent(t *testing.T) {
	t.Parallel()
	// given
	repository := &stubRepository{}
	service := &Service{store: repository, now: time.Now}

	// when
	err := service.StoreUserEvent(t.Context(), UserEvent{ID: "1", Type: "LOGIN"})

	// then
	if err != nil {
		t.Fatalf("StoreUserEvent() error = %v", err)
	}
	if len(repository.saved) != 1 {
		t.Fatalf("saved %d events, want 1", len(repository.saved))
	}
	if got := repository.saved[0].ID; got != "1" {
		t.Errorf("saved ID = %q, want 1", got)
	}
}
