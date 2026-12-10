package permissions

import (
	"slices"
	"testing"
)

func TestStaticStoreReturnsSameListForEveryUser(t *testing.T) {
	t.Parallel()
	// given
	store := NewStaticStore()

	// when
	alice, _ := store.FindPermissions(t.Context(), "alice")
	bob, _ := store.FindPermissions(t.Context(), "bob")

	// then
	want := []string{"events:read", "events:write", "users:read"}
	if !slices.Equal(alice, want) {
		t.Errorf("alice = %v, want %v", alice, want)
	}
	if !slices.Equal(bob, want) {
		t.Errorf("bob = %v, want %v", bob, want)
	}
}

func TestStaticStoreReturnsACopy(t *testing.T) {
	t.Parallel()
	// given
	store := NewStaticStore()
	first, _ := store.FindPermissions(t.Context(), "alice")
	first[0] = "changed"

	// when
	second, _ := store.FindPermissions(t.Context(), "alice")

	// then
	if second[0] != "events:read" {
		t.Errorf("second[0] = %q, want events:read", second[0])
	}
}
