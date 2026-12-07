package events

import (
	"context"
	"errors"
	"testing"
	"time"
)

type fakeMessage struct {
	data       string
	acked      bool
	naked      bool
	terminated bool
}

func (m *fakeMessage) Data() []byte                     { return []byte(m.data) }
func (m *fakeMessage) Subject() string                  { return "keycloak.event.user.LOGIN" }
func (m *fakeMessage) Ack() error                       { m.acked = true; return nil }
func (m *fakeMessage) NakWithDelay(time.Duration) error { m.naked = true; return nil }
func (m *fakeMessage) Term() error                      { m.terminated = true; return nil }

type failingMessage struct{ fakeMessage }

func (m *failingMessage) Ack() error { return errors.New("connection closed") }

type fakeStorer struct {
	err   error
	saved []UserEvent
}

func (s *fakeStorer) StoreUserEvent(_ context.Context, event UserEvent) error {
	if s.err != nil {
		return s.err
	}
	s.saved = append(s.saved, event)
	return nil
}

func TestHandle(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name           string
		data           string
		saveErr        error
		wantSaved      int
		wantAcked      bool
		wantNaked      bool
		wantTerminated bool
	}{
		{"valid event", `{"id":"1","time":1700000000000,"type":"LOGIN","realmName":"ciba"}`, nil, 1, true, false, false},
		{"event with error", `{"id":"2","type":"LOGIN_ERROR","error":"invalid_user_credentials"}`, nil, 1, true, false, false},
		{"database down", `{"id":"3","type":"LOGIN"}`, errors.New("connection refused"), 0, false, true, false},
		{"invalid JSON", `not json`, nil, 0, false, false, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			// given
			msg := &fakeMessage{data: tt.data}
			storer := &fakeStorer{err: tt.saveErr}

			// when
			handle(t.Context(), storer, msg)

			// then
			if len(storer.saved) != tt.wantSaved {
				t.Errorf("saved %d events, want %d", len(storer.saved), tt.wantSaved)
			}
			if msg.acked != tt.wantAcked {
				t.Errorf("acked = %v, want %v", msg.acked, tt.wantAcked)
			}
			if msg.naked != tt.wantNaked {
				t.Errorf("naked = %v, want %v", msg.naked, tt.wantNaked)
			}
			if msg.terminated != tt.wantTerminated {
				t.Errorf("terminated = %v, want %v", msg.terminated, tt.wantTerminated)
			}
		})
	}
}

func TestHandleDoesNotPanicWhenAckFails(t *testing.T) {
	t.Parallel()
	// given
	msg := &failingMessage{fakeMessage{data: `{"id":"1","type":"LOGIN"}`}}

	// when / then
	handle(t.Context(), &fakeStorer{}, msg)
}
