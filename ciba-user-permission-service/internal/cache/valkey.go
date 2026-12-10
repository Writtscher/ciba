// Package cache keeps the permissions of users in Valkey.
package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"time"

	"github.com/valkey-io/valkey-go"
)

const keyPrefix = "permissions:"

// Valkey caches the permissions of users in Valkey, as a JSON array under
// "permissions:<userId>" without expiry. Every call is bounded by its timeout.
type Valkey struct {
	client  valkey.Client
	timeout time.Duration
}

// NewValkey connects to the Valkey server at addr and checks it with a PING, both bounded by
// timeout. It fails if Valkey is not reachable. Once connected, the client reconnects on its own.
func NewValkey(ctx context.Context, addr string, timeout time.Duration) (*Valkey, error) {
	client, err := valkey.NewClient(valkey.ClientOption{
		InitAddress:      []string{addr},
		Dialer:           net.Dialer{Timeout: timeout},
		ConnWriteTimeout: timeout,
	})
	if err != nil {
		return nil, fmt.Errorf("connect to valkey at %s: %w", addr, err)
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	if err := client.Do(ctx, client.B().Ping().Build()).Error(); err != nil {
		client.Close()
		return nil, fmt.Errorf("ping valkey at %s: %w", addr, err)
	}
	return &Valkey{client: client, timeout: timeout}, nil
}

// Get returns the cached permissions of the user and whether there were any.
func (v *Valkey) Get(ctx context.Context, userID string) ([]string, bool, error) {
	client := v.client
	ctx, cancel := context.WithTimeout(ctx, v.timeout)
	defer cancel()

	value, err := client.Do(ctx, client.B().Get().Key(keyPrefix+userID).Build()).AsBytes()
	if valkey.IsValkeyNil(err) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("get permissions of user %s: %w", userID, err)
	}
	permissions := []string{}
	if err := json.Unmarshal(value, &permissions); err != nil {
		return nil, false, fmt.Errorf("decode permissions of user %s: %w", userID, err)
	}
	return permissions, true, nil
}

// Set caches the permissions of the user.
func (v *Valkey) Set(ctx context.Context, userID string, permissions []string) error {
	client := v.client
	value, err := json.Marshal(permissions)
	if err != nil {
		return fmt.Errorf("encode permissions of user %s: %w", userID, err)
	}
	ctx, cancel := context.WithTimeout(ctx, v.timeout)
	defer cancel()

	set := client.B().Set().Key(keyPrefix + userID).Value(string(value)).Build()
	if err := client.Do(ctx, set).Error(); err != nil {
		return fmt.Errorf("set permissions of user %s: %w", userID, err)
	}
	return nil
}

// Delete removes the cached permissions of the user; a missing entry is no error.
func (v *Valkey) Delete(ctx context.Context, userID string) error {
	client := v.client
	ctx, cancel := context.WithTimeout(ctx, v.timeout)
	defer cancel()

	if err := client.Do(ctx, client.B().Del().Key(keyPrefix+userID).Build()).Error(); err != nil {
		return fmt.Errorf("delete permissions of user %s: %w", userID, err)
	}
	return nil
}

// Close closes the connection.
func (v *Valkey) Close() {
	v.client.Close()
}
