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
	// given
	now := time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)
	repository := &stubRepository{}
	service := &EventService{store: repository, now: func() time.Time { return now }}

	// when
	found, err := service.FindUserEvents(context.Background(), "ciba", 3)

	// then
	if err != nil || len(found) != 1 {
		t.Fatalf("FindUserEvents() = %v, %v, want one event", found, err)
	}
	wantSince := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	if repository.gotRealm != "ciba" || !repository.gotSince.Equal(wantSince) {
		t.Fatalf("FindSince(%q, %v), want (ciba, %v)", repository.gotRealm, repository.gotSince, wantSince)
	}
}

func TestStoreUserEventSavesTheEvent(t *testing.T) {
	// given
	repository := &stubRepository{}
	service := &EventService{store: repository, now: time.Now}

	// when
	err := service.StoreUserEvent(context.Background(), UserEvent{ID: "1", Type: "LOGIN"})

	// then
	if err != nil || len(repository.saved) != 1 || repository.saved[0].ID != "1" {
		t.Fatalf("saved %v, err %v, want event 1", repository.saved, err)
	}
}
