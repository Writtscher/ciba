package events

import (
	"errors"
	"testing"
)

type fakeMessage struct {
	data       string
	acked      bool
	terminated bool
}

func (m *fakeMessage) Data() []byte    { return []byte(m.data) }
func (m *fakeMessage) Subject() string { return "keycloak.event.user.LOGIN" }
func (m *fakeMessage) Ack() error      { m.acked = true; return nil }
func (m *fakeMessage) Term() error     { m.terminated = true; return nil }

type failingMessage struct{ fakeMessage }

func (m *failingMessage) Ack() error { return errors.New("connection closed") }

func TestHandle(t *testing.T) {
	tests := []struct {
		name           string
		data           string
		wantAcked      bool
		wantTerminated bool
	}{
		{"valid event", `{"id":"1","time":1700000000000,"type":"LOGIN","realmName":"ciba"}`, true, false},
		{"event with error", `{"id":"2","type":"LOGIN_ERROR","error":"invalid_user_credentials"}`, true, false},
		{"invalid JSON", `not json`, false, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// given
			msg := &fakeMessage{data: tt.data}

			// when
			handle(msg)

			// then
			if msg.acked != tt.wantAcked {
				t.Fatalf("acked = %v, want %v", msg.acked, tt.wantAcked)
			}
			if msg.terminated != tt.wantTerminated {
				t.Fatalf("terminated = %v, want %v", msg.terminated, tt.wantTerminated)
			}
		})
	}
}

func TestHandleDoesNotPanicWhenAckFails(t *testing.T) {
	// given
	msg := &failingMessage{fakeMessage{data: `{"id":"1","type":"LOGIN"}`}}

	// when / then
	handle(msg)
}
