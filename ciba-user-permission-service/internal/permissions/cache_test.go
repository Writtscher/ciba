package permissions

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
)

// stubCache keeps the entries in a map and records what is set.
type stubCache struct {
	entries   map[string][]string
	getErr    error
	setErr    error
	deleteErr error
	sets      map[string][]string
	deletes   []string
}

func newStubCache() *stubCache {
	return &stubCache{entries: map[string][]string{}, sets: map[string][]string{}}
}

func (c *stubCache) Get(_ context.Context, userID string) ([]string, bool, error) {
	if c.getErr != nil {
		return nil, false, c.getErr
	}
	permissions, found := c.entries[userID]
	return permissions, found, nil
}

func (c *stubCache) Set(_ context.Context, userID string, permissions []string) error {
	c.sets[userID] = permissions
	return c.setErr
}

func (c *stubCache) Delete(_ context.Context, userID string) error {
	c.deletes = append(c.deletes, userID)
	return c.deleteErr
}

// countingFinder is a store that counts how often it is asked.
type countingFinder struct {
	stubFinder
	calls int
}

func (f *countingFinder) FindPermissions(ctx context.Context, userID string) ([]string, error) {
	f.calls++
	return f.stubFinder.FindPermissions(ctx, userID)
}

func cacheRequests(t *testing.T, store *CachedStore, result string) float64 {
	t.Helper()
	return testutil.ToFloat64(store.requests.WithLabelValues(result))
}

func TestCachedStoreReturnsHitWithoutAskingTheStore(t *testing.T) {
	t.Parallel()
	// given
	cache := newStubCache()
	cache.entries["alice"] = []string{"events:read"}
	store := &countingFinder{stubFinder: stubFinder{permissions: []string{"users:read"}}}
	cached := NewCachedStore(store, cache, prometheus.NewRegistry())

	// when
	got, err := cached.FindPermissions(t.Context(), "alice")

	// then
	if err != nil {
		t.Fatalf("FindPermissions() error = %v", err)
	}
	if !slices.Equal(got, []string{"events:read"}) {
		t.Errorf("permissions = %v, want [events:read]", got)
	}
	if store.calls != 0 {
		t.Errorf("store calls = %d, want 0", store.calls)
	}
	if got := cacheRequests(t, cached, "hit"); got != 1 {
		t.Errorf("hit = %v, want 1", got)
	}
}

func TestCachedStoreReadsStoreAndFillsCacheOnMiss(t *testing.T) {
	t.Parallel()
	// given
	cache := newStubCache()
	store := &countingFinder{stubFinder: stubFinder{permissions: []string{"users:read"}}}
	cached := NewCachedStore(store, cache, prometheus.NewRegistry())

	// when
	got, err := cached.FindPermissions(t.Context(), "alice")

	// then
	if err != nil {
		t.Fatalf("FindPermissions() error = %v", err)
	}
	if !slices.Equal(got, []string{"users:read"}) {
		t.Errorf("permissions = %v, want [users:read]", got)
	}
	if !slices.Equal(cache.sets["alice"], []string{"users:read"}) {
		t.Errorf("cached = %v, want [users:read]", cache.sets["alice"])
	}
	if got := cacheRequests(t, cached, "miss"); got != 1 {
		t.Errorf("miss = %v, want 1", got)
	}
}

func TestCachedStoreFallsBackToStoreWhenCacheFails(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		getErr error
		setErr error
	}{
		{name: "get fails", getErr: errors.New("get boom")},
		{name: "set fails", setErr: errors.New("set boom")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			// given
			cache := newStubCache()
			cache.getErr = tt.getErr
			cache.setErr = tt.setErr
			store := &countingFinder{stubFinder: stubFinder{permissions: []string{"users:read"}}}
			cached := NewCachedStore(store, cache, prometheus.NewRegistry())

			// when
			got, err := cached.FindPermissions(t.Context(), "alice")

			// then
			if err != nil {
				t.Fatalf("FindPermissions() error = %v", err)
			}
			if !slices.Equal(got, []string{"users:read"}) {
				t.Errorf("permissions = %v, want [users:read]", got)
			}
			if got := cacheRequests(t, cached, "error"); got != 1 {
				t.Errorf("error = %v, want 1", got)
			}
		})
	}
}

func TestCachedStoreReturnsStoreErrorAndCachesNothing(t *testing.T) {
	t.Parallel()
	// given
	storeErr := errors.New("store boom")
	cache := newStubCache()
	cached := NewCachedStore(
		&countingFinder{stubFinder: stubFinder{err: storeErr}},
		cache,
		prometheus.NewRegistry(),
	)

	// when
	_, err := cached.FindPermissions(t.Context(), "alice")

	// then
	if !errors.Is(err, storeErr) {
		t.Errorf("error = %v, want %v", err, storeErr)
	}
	if len(cache.sets) != 0 {
		t.Errorf("cached = %v, want nothing", cache.sets)
	}
}

func TestCachedStoreSetPermissionsWritesStoreAndCache(t *testing.T) {
	t.Parallel()
	// given
	cache := newStubCache()
	store := stubFinder{set: map[string][]string{}}
	cached := NewCachedStore(store, cache, prometheus.NewRegistry())

	// when
	err := cached.SetPermissions(t.Context(), "alice", []string{"users:read"})

	// then
	if err != nil {
		t.Fatalf("SetPermissions() error = %v", err)
	}
	if !slices.Equal(store.set["alice"], []string{"users:read"}) {
		t.Errorf("stored = %v, want [users:read]", store.set["alice"])
	}
	if !slices.Equal(cache.sets["alice"], []string{"users:read"}) {
		t.Errorf("cached = %v, want [users:read]", cache.sets["alice"])
	}
	if len(cache.deletes) != 0 {
		t.Errorf("deleted = %v, want nothing", cache.deletes)
	}
}

func TestCachedStoreSetPermissionsLeavesCacheOnStoreError(t *testing.T) {
	t.Parallel()
	// given
	storeErr := errors.New("store boom")
	cache := newStubCache()
	cached := NewCachedStore(stubFinder{setErr: storeErr}, cache, prometheus.NewRegistry())

	// when
	err := cached.SetPermissions(t.Context(), "alice", []string{"users:read"})

	// then
	if !errors.Is(err, storeErr) {
		t.Errorf("error = %v, want %v", err, storeErr)
	}
	if len(cache.sets) != 0 {
		t.Errorf("cached = %v, want nothing", cache.sets)
	}
	if len(cache.deletes) != 0 {
		t.Errorf("deleted = %v, want nothing", cache.deletes)
	}
}

func TestCachedStoreSetPermissionsDeletesEntryWhenCacheWriteFails(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name      string
		deleteErr error
		wantError float64
	}{
		{name: "delete works", wantError: 1},
		{name: "delete fails", deleteErr: errors.New("delete boom"), wantError: 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			// given
			cache := newStubCache()
			cache.setErr = errors.New("set boom")
			cache.deleteErr = tt.deleteErr
			store := stubFinder{set: map[string][]string{}}
			cached := NewCachedStore(store, cache, prometheus.NewRegistry())

			// when
			err := cached.SetPermissions(t.Context(), "alice", []string{"users:read"})

			// then
			if err != nil {
				t.Fatalf("SetPermissions() error = %v", err)
			}
			if !slices.Equal(store.set["alice"], []string{"users:read"}) {
				t.Errorf("stored = %v, want [users:read]", store.set["alice"])
			}
			if !slices.Equal(cache.deletes, []string{"alice"}) {
				t.Errorf("deleted = %v, want [alice]", cache.deletes)
			}
			if got := cacheRequests(t, cached, "error"); got != tt.wantError {
				t.Errorf("error = %v, want %v", got, tt.wantError)
			}
		})
	}
}
