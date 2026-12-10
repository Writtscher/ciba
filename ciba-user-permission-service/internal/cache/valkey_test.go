package cache

import (
	"net"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	tcvalkey "github.com/testcontainers/testcontainers-go/modules/valkey"
	"github.com/valkey-io/valkey-go"
)

const testTimeout = 2 * time.Second

// startValkey starts Valkey and returns its address. The test is skipped without Docker.
func startValkey(t *testing.T) string {
	t.Helper()
	testcontainers.SkipIfProviderIsNotHealthy(t)

	container, err := tcvalkey.Run(t.Context(), "valkey/valkey:8-alpine")
	testcontainers.CleanupContainer(t, container)
	if err != nil {
		t.Fatalf("start valkey: %v", err)
	}
	addr, err := container.Endpoint(t.Context(), "")
	if err != nil {
		t.Fatalf("endpoint: %v", err)
	}
	return addr
}

func newValkey(t *testing.T, addr string, timeout time.Duration) *Valkey {
	t.Helper()
	v := NewValkey(addr, timeout)
	t.Cleanup(v.Close)
	return v
}

func TestGetReportsMiss(t *testing.T) {
	t.Parallel()
	// given
	v := newValkey(t, startValkey(t), testTimeout)

	// when
	_, found, err := v.Get(t.Context(), "alice")

	// then
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if found {
		t.Error("found = true, want false")
	}
}

func TestSetThenGet(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name        string
		permissions []string
	}{
		{name: "permissions", permissions: []string{"events:read", "users:read"}},
		{name: "empty list", permissions: []string{}},
	}
	addr := startValkey(t)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			// given
			v := newValkey(t, addr, testTimeout)
			if err := v.Set(t.Context(), tt.name, tt.permissions); err != nil {
				t.Fatalf("Set() error = %v", err)
			}

			// when
			got, found, err := v.Get(t.Context(), tt.name)

			// then
			if err != nil {
				t.Fatalf("Get() error = %v", err)
			}
			if !found {
				t.Fatal("found = false, want true")
			}
			if got == nil {
				t.Error("permissions = nil, want a list")
			}
			if !slices.Equal(got, tt.permissions) {
				t.Errorf("permissions = %v, want %v", got, tt.permissions)
			}
		})
	}
}

func TestDeleteRemovesTheEntry(t *testing.T) {
	t.Parallel()
	// given
	v := newValkey(t, startValkey(t), testTimeout)
	if err := v.Set(t.Context(), "alice", []string{"users:read"}); err != nil {
		t.Fatalf("Set() error = %v", err)
	}

	// when
	err := v.Delete(t.Context(), "alice")

	// then
	if err != nil {
		t.Fatalf("Delete() error = %v", err)
	}
	if _, found, _ := v.Get(t.Context(), "alice"); found {
		t.Error("found = true after Delete, want false")
	}
	if err := v.Delete(t.Context(), "bob"); err != nil {
		t.Errorf("Delete() of a missing entry error = %v, want nil", err)
	}
}

func TestGetFailsOnInvalidJSON(t *testing.T) {
	t.Parallel()
	// given
	addr := startValkey(t)
	raw, err := valkey.NewClient(valkey.ClientOption{InitAddress: []string{addr}})
	if err != nil {
		t.Fatalf("raw client: %v", err)
	}
	defer raw.Close()
	set := raw.B().Set().Key("permissions:alice").Value("not json").Build()
	if err := raw.Do(t.Context(), set).Error(); err != nil {
		t.Fatalf("raw set: %v", err)
	}
	v := newValkey(t, addr, testTimeout)

	// when
	_, _, err = v.Get(t.Context(), "alice")

	// then
	if err == nil {
		t.Error("Get() error = nil, want an error")
	}
}

func TestCallsFailWithinTimeoutWhenValkeyHangs(t *testing.T) {
	t.Parallel()
	// given
	addr := startHangingServer(t)
	const timeout = 200 * time.Millisecond
	v := newValkey(t, addr, timeout)
	start := time.Now()

	// when
	_, _, err := v.Get(t.Context(), "alice")

	// then
	if err == nil {
		t.Error("Get() error = nil, want an error")
	}
	if elapsed := time.Since(start); elapsed > timeout+100*time.Millisecond {
		t.Errorf("took %v, want at most about %v", elapsed, timeout)
	}
}

func TestConcurrentCallsFailWithinTimeoutWhenValkeyHangs(t *testing.T) {
	t.Parallel()
	// given
	addr := startHangingServer(t)
	const timeout = 200 * time.Millisecond
	v := newValkey(t, addr, timeout)
	durations := make(chan time.Duration, 10)

	// when
	for range cap(durations) {
		go func() {
			start := time.Now()
			_, _, _ = v.Get(t.Context(), "alice")
			durations <- time.Since(start)
		}()
	}

	// then
	for range cap(durations) {
		if elapsed := <-durations; elapsed > timeout+100*time.Millisecond {
			t.Errorf("a call took %v, want at most about %v", elapsed, timeout)
		}
	}
}

// startHangingServer accepts TCP connections but never answers, like a hanging Valkey.
func startHangingServer(t *testing.T) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	// conns is written by the accepting goroutine and read by the cleanup, guarded by mu.
	var mu sync.Mutex
	var conns []net.Conn
	t.Cleanup(func() {
		_ = listener.Close()
		mu.Lock()
		defer mu.Unlock()
		for _, conn := range conns {
			_ = conn.Close()
		}
	})
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			mu.Lock()
			conns = append(conns, conn)
			mu.Unlock()
		}
	}()
	return listener.Addr().String()
}

func TestCallsFailQuicklyWithoutValkey(t *testing.T) {
	t.Parallel()
	// given
	v := newValkey(t, "127.0.0.1:1", 50*time.Millisecond)
	start := time.Now()

	// when
	_, _, getErr := v.Get(t.Context(), "alice")
	setErr := v.Set(t.Context(), "alice", []string{"events:read"})
	deleteErr := v.Delete(t.Context(), "alice")

	// then
	if getErr == nil {
		t.Error("Get() error = nil, want an error")
	}
	if setErr == nil {
		t.Error("Set() error = nil, want an error")
	}
	if deleteErr == nil {
		t.Error("Delete() error = nil, want an error")
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Errorf("took %v, want less than 1s", elapsed)
	}
}
