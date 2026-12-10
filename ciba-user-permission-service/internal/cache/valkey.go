// Package cache keeps the permissions of users in Valkey.
package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"sync"
	"time"

	"github.com/valkey-io/valkey-go"
)

const (
	keyPrefix = "permissions:"
	// reconnectInterval keeps requests from each waiting for a connect while Valkey is down.
	reconnectInterval = time.Second
)

// Valkey caches the permissions of users in Valkey, as a JSON array under
// "permissions:<userId>" without expiry. Every call is bounded by its timeout.
type Valkey struct {
	addr    string
	timeout time.Duration

	// mu guards client and lastFailure; written by the first call that connects, read by all.
	mu          sync.Mutex
	client      valkey.Client
	lastFailure time.Time
}

// NewValkey returns a Valkey for the server at addr. It connects on first use, so the service
// starts even while Valkey is down.
func NewValkey(addr string, timeout time.Duration) *Valkey {
	return &Valkey{addr: addr, timeout: timeout}
}

// Get returns the cached permissions of the user and whether there were any.
func (v *Valkey) Get(ctx context.Context, userID string) ([]string, bool, error) {
	client, err := v.connect()
	if err != nil {
		return nil, false, err
	}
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
	client, err := v.connect()
	if err != nil {
		return err
	}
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
	client, err := v.connect()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, v.timeout)
	defer cancel()

	if err := client.Do(ctx, client.B().Del().Key(keyPrefix+userID).Build()).Error(); err != nil {
		return fmt.Errorf("delete permissions of user %s: %w", userID, err)
	}
	return nil
}

// Close closes the connection, if there is one.
func (v *Valkey) Close() {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.client != nil {
		v.client.Close()
	}
}

// connect returns the client and creates it on first use. valkey.NewClient fails while Valkey is
// down; after a failure it is tried again only after reconnectInterval.
func (v *Valkey) connect() (valkey.Client, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.client != nil {
		return v.client, nil
	}
	if time.Since(v.lastFailure) < reconnectInterval {
		return nil, fmt.Errorf("connect to valkey at %s: waiting before the next try", v.addr)
	}
	client, err := valkey.NewClient(valkey.ClientOption{
		InitAddress:      []string{v.addr},
		Dialer:           net.Dialer{Timeout: v.timeout},
		ConnWriteTimeout: v.timeout,
	})
	if err != nil {
		v.lastFailure = time.Now()
		return nil, fmt.Errorf("connect to valkey at %s: %w", v.addr, err)
	}
	v.client = client
	return client, nil
}
