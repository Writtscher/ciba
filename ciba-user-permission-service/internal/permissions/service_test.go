package permissions

import (
	"context"
	"errors"
	"slices"
	"testing"
)

// stubFinder answers with fixed permissions or errors and records what is set.
type stubFinder struct {
	permissions []string
	err         error
	setErr      error
	set         map[string][]string
}

func (s stubFinder) FindPermissions(context.Context, string) ([]string, error) {
	return s.permissions, s.err
}

func (s stubFinder) SetPermissions(_ context.Context, userID string, permissions []string) error {
	if s.set != nil {
		s.set[userID] = permissions
	}
	return s.setErr
}

func TestServiceFindPermissions(t *testing.T) {
	t.Parallel()
	// given
	service := NewService(stubFinder{permissions: []string{"events:read"}})

	// when
	got, err := service.FindPermissions(t.Context(), "alice")

	// then
	if err != nil {
		t.Fatalf("FindPermissions() error = %v", err)
	}
	if !slices.Equal(got, []string{"events:read"}) {
		t.Errorf("permissions = %v, want [events:read]", got)
	}
}

func TestServiceFindPermissionsWrapsStoreError(t *testing.T) {
	t.Parallel()
	// given
	storeErr := errors.New("boom")
	service := NewService(stubFinder{err: storeErr})

	// when
	_, err := service.FindPermissions(t.Context(), "alice")

	// then
	if !errors.Is(err, storeErr) {
		t.Errorf("error = %v, want it to wrap %v", err, storeErr)
	}
}

func TestServiceSetPermissionsRemovesDuplicatesInOrder(t *testing.T) {
	t.Parallel()
	// given
	store := stubFinder{set: map[string][]string{}}
	service := NewService(store)

	// when
	got, err := service.SetPermissions(
		t.Context(),
		"alice",
		[]string{"users:read", "events:read", "users:read"},
	)

	// then
	if err != nil {
		t.Fatalf("SetPermissions() error = %v", err)
	}
	want := []string{"users:read", "events:read"}
	if !slices.Equal(got, want) {
		t.Errorf("returned = %v, want %v", got, want)
	}
	if !slices.Equal(store.set["alice"], want) {
		t.Errorf("stored = %v, want %v", store.set["alice"], want)
	}
}

func TestServiceSetPermissionsKeepsAnEmptyList(t *testing.T) {
	t.Parallel()
	// given
	store := stubFinder{set: map[string][]string{}}
	service := NewService(store)

	// when
	got, err := service.SetPermissions(t.Context(), "alice", []string{})

	// then
	if err != nil {
		t.Fatalf("SetPermissions() error = %v", err)
	}
	if got == nil {
		t.Error("returned = nil, want an empty list")
	}
	if store.set["alice"] == nil {
		t.Error("stored = nil, want an empty list")
	}
}

func TestServiceSetPermissionsWrapsStoreError(t *testing.T) {
	t.Parallel()
	// given
	storeErr := errors.New("boom")
	service := NewService(stubFinder{setErr: storeErr})

	// when
	_, err := service.SetPermissions(t.Context(), "alice", []string{"users:read"})

	// then
	if !errors.Is(err, storeErr) {
		t.Errorf("error = %v, want it to wrap %v", err, storeErr)
	}
}
