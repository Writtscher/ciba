package permissions

import (
	"context"
	"errors"
	"slices"
	"testing"
)

type stubFinder struct {
	permissions []string
	err         error
}

func (s stubFinder) FindPermissions(context.Context, string) ([]string, error) {
	return s.permissions, s.err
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
