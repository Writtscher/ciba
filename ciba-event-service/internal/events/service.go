package events

import (
	"context"
	"time"
)

// userEventRepository is the part of Store the service needs.
type userEventRepository interface {
	Save(ctx context.Context, event UserEvent) error
	FindSince(ctx context.Context, realm string, since time.Time) ([]UserEvent, error)
}

// Service stores and finds user events.
type Service struct {
	store userEventRepository
	now   func() time.Time
}

// NewService returns a Service that keeps the events in store.
func NewService(store *Store) *Service {
	return &Service{store: store, now: time.Now}
}

// StoreUserEvent stores a user event; storing it again leaves it unchanged.
func (s *Service) StoreUserEvent(ctx context.Context, event UserEvent) error {
	return s.store.Save(ctx, event)
}

// FindUserEvents returns the user events of a realm from the last days by event time, newest
// first.
func (s *Service) FindUserEvents(ctx context.Context, realm string, days int) ([]UserEvent, error) {
	return s.store.FindSince(ctx, realm, s.now().AddDate(0, 0, -days))
}
