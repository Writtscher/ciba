// Package events reads the Keycloak user events from NATS JetStream and stores them.
package events

import (
	"context"
	"fmt"
	"log/slog"
	"sync/atomic"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

const (
	userEventSubjects = "keycloak.event.user.>"
	retryInterval     = 5 * time.Second
)

// Consumer reads user events through a durable JetStream consumer, so after a restart it
// continues where it stopped.
type Consumer struct {
	// Set in Run, read by IsHealthy from the HTTP server's goroutines.
	conn     atomic.Pointer[nats.Conn]
	consumer string
	saver    Saver
	stream   string
	url      string
}

func NewConsumer(url, stream, consumer string, saver Saver) *Consumer {
	return &Consumer{consumer: consumer, saver: saver, stream: stream, url: url}
}

// IsHealthy reports whether the NATS connection is up.
func (c *Consumer) IsHealthy() bool {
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
	consumeContext, err := consumer.Consume(func(msg jetstream.Msg) { handle(handleCtx, c.saver, msg) })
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
