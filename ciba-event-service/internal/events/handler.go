package events

import (
	"encoding/json"
	"log/slog"
	"time"
)

// message is the part of jetstream.Msg the handler needs.
type message interface {
	Data() []byte
	Subject() string
	Ack() error
	Term() error
}

// handle logs a user event and acknowledges it. A message that is no valid user event is
// terminated, so JetStream does not deliver it again.
func handle(msg message) {
	var event UserEvent
	if err := json.Unmarshal(msg.Data(), &event); err != nil {
		slog.Warn("user event not readable, dropped", "subject", msg.Subject(), "error", err)
		if err := msg.Term(); err != nil {
			slog.Warn("user event not terminated", "subject", msg.Subject(), "error", err)
		}
		return
	}

	attrs := []any{
		"id", event.ID,
		"type", event.Type,
		"realm", event.RealmName,
		"clientId", event.ClientID,
		"userId", event.UserID,
		"eventTime", time.UnixMilli(event.Time).UTC(),
	}
	if event.Error != "" {
		attrs = append(attrs, "error", event.Error)
	}
	slog.Info("user event received", attrs...)

	if err := msg.Ack(); err != nil {
		slog.Warn("user event not acknowledged", "id", event.ID, "error", err)
	}
}
