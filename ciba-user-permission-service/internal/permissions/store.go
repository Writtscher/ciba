// Package permissions answers which permissions a user has.
package permissions

import (
	"context"
	"slices"
)

// staticPermissions is the list every user gets until permissions are stored.
var staticPermissions = []string{"events:read", "events:write", "users:read"}

// StaticStore returns the same permissions for every user.
type StaticStore struct{}

// NewStaticStore returns a StaticStore.
func NewStaticStore() *StaticStore {
	return &StaticStore{}
}

// FindPermissions returns a copy of the static list, so callers cannot change it.
func (*StaticStore) FindPermissions(context.Context, string) ([]string, error) {
	return slices.Clone(staticPermissions), nil
}
