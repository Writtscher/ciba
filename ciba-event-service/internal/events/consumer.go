// Package events handles the Keycloak user events: the consumer reads them from NATS JetStream,
// the service stores and finds them through the Store, the handler serves them over HTTP.
package events

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"sync/atomic"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
	"github.com/prometheus/client_golang/prometheus"
)

// Consumer reads user events through a durable JetStream consumer, so after a restart it
// continues where it stopped.
type Consumer struct {
	// Set in Run, read by IsHealthy from the HTTP server's goroutines.
	conn     atomic.Pointer[nats.Conn]
	consumer string
	metrics  *consumerMetrics
	service  userEventStorer
	stream   string
	url      string
}

// NewConsumer returns a Consumer that reads the stream at url through the durable consumer
// and stores the events through service. It registers its metrics in registerer.
func NewConsumer(
	url, stream, consumer string,
	service *Service,
	registerer prometheus.Registerer,
) *Consumer {
	return &Consumer{
		consumer: consumer,
		metrics:  newConsumerMetrics(registerer),
		service:  service,
		stream:   stream,
		url:      url,
	}
}

// IsHealthy reports whether the NATS connection is up.
func (c *Consumer) IsHealthy(_ context.Context) bool {
	conn := c.conn.Load()
	return conn != nil && conn.IsConnected()
}

// Run connects to NATS and handles user events until ctx is done. NATS being down at start
// does not stop the service: the client keeps reconnecting, and the consumer is set up as soon
// as the stream is reachable.
func (c *Consumer) Run(ctx context.Context) error {
	conn, err := nats.Connect(
		c.url,
		nats.Name("ciba-event-service"),
		nats.RetryOnFailedConnect(true),
		nats.MaxReconnects(-1),
		nats.ConnectHandler(func(conn *nats.Conn) { slog.Info("nats connected", "url", conn.ConnectedUrl()) }),
		nats.ReconnectHandler(func(conn *nats.Conn) { slog.Info("nats reconnected", "url", conn.ConnectedUrl()) }),
		nats.DisconnectErrHandler(func(_ *nats.Conn, err error) {
			// err is nil when the service closes the connection itself.
			if err != nil {
				slog.Warn("nats disconnected", "error", err)
			}
		}),
	)
	if err != nil {
		return fmt.Errorf("connect to nats %s: %w", c.url, err)
	}
	c.conn.Store(conn)
	defer conn.Close()

	js, err := jetstream.New(conn)
	if err != nil {
		return fmt.Errorf("create jetstream context: %w", err)
	}

	consumer := c.setUpConsumer(ctx, js)
	if consumer == nil {
		return nil
	}

	// Events still being handled when ctx is done are finished during the drain below.
	handleCtx := context.WithoutCancel(ctx)
	consumeContext, err := consumer.Consume(
		func(msg jetstream.Msg) { handle(handleCtx, c.service, msg, c.metrics) },
	)
	if err != nil {
		return fmt.Errorf("consume user events: %w", err)
	}
	slog.Info("nats consumer started", "stream", c.stream, "consumer", c.consumer)

	<-ctx.Done()
	consumeContext.Drain()
	<-consumeContext.Closed()
	slog.Info("nats consumer stopped")
	return nil
}

// setUpConsumer creates or updates the durable consumer. It retries until the stream exists,
// because ciba-keycloak creates the stream and may start later. It returns nil when ctx is done
// first.
func (c *Consumer) setUpConsumer(ctx context.Context, js jetstream.JetStream) jetstream.Consumer {
	config := jetstream.ConsumerConfig{
		Durable:       c.consumer,
		FilterSubject: userEventSubjects,
		AckPolicy:     jetstream.AckExplicitPolicy,
		DeliverPolicy: jetstream.DeliverAllPolicy,
	}
	for {
		consumer, err := js.CreateOrUpdateConsumer(ctx, c.stream, config)
		if err == nil {
			return consumer
		}
		if ctx.Err() != nil {
			return nil
		}
		slog.Warn("nats consumer not set up, retrying", "stream", c.stream, "in", retryInterval, "error", err)

		select {
		case <-ctx.Done():
			return nil
		case <-time.After(retryInterval):
		}
	}
}

const (
	userEventSubjects = "keycloak.event.user.>"
	retryInterval     = 5 * time.Second
	saveTimeout       = 5 * time.Second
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

// userEventStorer is the part of Service the consumer needs.
type userEventStorer interface {
	StoreUserEvent(ctx context.Context, event UserEvent) error
}

// handle stores a user event and acknowledges it. An event that cannot be stored is not
// acknowledged, so JetStream delivers it again. A message that is no valid user event is
// terminated, so JetStream does not deliver it again.
func handle(ctx context.Context, service userEventStorer, msg message, metrics *consumerMetrics) {
	var event UserEvent
	if err := json.Unmarshal(msg.Data(), &event); err != nil {
		slog.Warn("user event not readable, dropped", "subject", msg.Subject(), "error", err)
		metrics.consumed.WithLabelValues(resultDropped).Inc()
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
	start := time.Now()
	err := service.StoreUserEvent(saveCtx, event)
	metrics.storeDuration.Observe(time.Since(start).Seconds())
	if err != nil {
		metrics.consumed.WithLabelValues(resultRedelivered).Inc()
		slog.Warn("user event not stored, redelivering", append(attrs, "in", redeliveryDelay, "cause", err)...)
		if err := msg.NakWithDelay(redeliveryDelay); err != nil {
			slog.Warn("user event not rejected", "id", event.ID, "error", err)
		}
		return
	}
	metrics.consumed.WithLabelValues(resultStored).Inc()
	slog.Info("user event stored", attrs...)

	if err := msg.Ack(); err != nil {
		slog.Warn("user event not acknowledged", "id", event.ID, "error", err)
	}
}
