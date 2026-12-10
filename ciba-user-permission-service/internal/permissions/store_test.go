package permissions

import (
	"slices"
	"testing"
)

var defaultList = []string{"events:read", "events:write", "users:read"}

func TestMemoryStoreReturnsDefaultsForUnknownUser(t *testing.T) {
	t.Parallel()
	// given
	store := NewMemoryStore()

	// when
	got, err := store.FindPermissions(t.Context(), "alice")

	// then
	if err != nil {
		t.Fatalf("FindPermissions() error = %v", err)
	}
	if !slices.Equal(got, defaultList) {
		t.Errorf("permissions = %v, want %v", got, defaultList)
	}
}

func TestMemoryStoreReturnsSetPermissionsOnlyForThatUser(t *testing.T) {
	t.Parallel()
	// given
	store := NewMemoryStore()
	if err := store.SetPermissions(t.Context(), "alice", []string{"users:read"}); err != nil {
		t.Fatalf("SetPermissions() error = %v", err)
	}

	// when
	alice, _ := store.FindPermissions(t.Context(), "alice")
	bob, _ := store.FindPermissions(t.Context(), "bob")

	// then
	if !slices.Equal(alice, []string{"users:read"}) {
		t.Errorf("alice = %v, want [users:read]", alice)
	}
	if !slices.Equal(bob, defaultList) {
		t.Errorf("bob = %v, want %v", bob, defaultList)
	}
}

func TestMemoryStoreKeepsAnEmptyList(t *testing.T) {
	t.Parallel()
	// given
	store := NewMemoryStore()
	if err := store.SetPermissions(t.Context(), "alice", []string{}); err != nil {
		t.Fatalf("SetPermissions() error = %v", err)
	}

	// when
	got, _ := store.FindPermissions(t.Context(), "alice")

	// then
	if got == nil {
		t.Error("permissions = nil, want an empty list")
	}
	if len(got) != 0 {
		t.Errorf("permissions = %v, want []", got)
	}
}

func TestMemoryStoreCannotBeChangedFromOutside(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		userID string
		change func(store *MemoryStore, t *testing.T)
		want   []string
	}{
		{
			name:   "returned default list",
			userID: "bob",
			change: func(store *MemoryStore, t *testing.T) {
				got, _ := store.FindPermissions(t.Context(), "bob")
				got[0] = "changed"
			},
			want: defaultList,
		},
		{
			name:   "list passed to set",
			userID: "alice",
			change: func(store *MemoryStore, t *testing.T) {
				input := []string{"users:read"}
				_ = store.SetPermissions(t.Context(), "alice", input)
				input[0] = "changed"
			},
			want: []string{"users:read"},
		},
		{
			name:   "returned set list",
			userID: "alice",
			change: func(store *MemoryStore, t *testing.T) {
				_ = store.SetPermissions(t.Context(), "alice", []string{"users:read"})
				got, _ := store.FindPermissions(t.Context(), "alice")
				got[0] = "changed"
			},
			want: []string{"users:read"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			// given
			store := NewMemoryStore()
			tt.change(store, t)

			// when
			got, _ := store.FindPermissions(t.Context(), tt.userID)

			// then
			if !slices.Equal(got, tt.want) {
				t.Errorf("permissions = %v, want %v", got, tt.want)
			}
		})
	}
}
