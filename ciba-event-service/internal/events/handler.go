package events

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"
)

const (
	saveTimeout = 5 * time.Second
	// How long JetStream waits before redelivering an event that could not be stored.
	redeliveryDelay = 5 * time.Second
)

// message is the part of jetstream.Msg the handler needs.
type message interface {
	Data() []byte
	Subject() string
	Ack() error
	NakWithDelay(delay time.Duration) error
	Term() error
}

// Saver stores user events.
type Saver interface {
	Save(ctx context.Context, event UserEvent) error
}

// handle stores a user event and acknowledges it. An event that cannot be stored is not
// acknowledged, so JetStream delivers it again. A message that is no valid user event is
// terminated, so JetStream does not deliver it again.
func handle(ctx context.Context, saver Saver, msg message) {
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

	saveCtx, cancel := context.WithTimeout(ctx, saveTimeout)
	defer cancel()
	if err := saver.Save(saveCtx, event); err != nil {
		slog.Warn("user event not stored, redelivering", append(attrs, "in", redeliveryDelay, "cause", err)...)
		if err := msg.NakWithDelay(redeliveryDelay); err != nil {
			slog.Warn("user event not rejected", "id", event.ID, "error", err)
		}
		return
	}
	slog.Info("user event stored", attrs...)

	if err := msg.Ack(); err != nil {
		slog.Warn("user event not acknowledged", "id", event.ID, "error", err)
	}
}
