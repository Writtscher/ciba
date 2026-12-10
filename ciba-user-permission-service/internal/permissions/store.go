// Package permissions answers which permissions a user has and lets them be set.
package permissions

import (
	"context"
	"slices"
	"sync"
)

// defaultPermissions is the list every user gets until permissions are set for them.
var defaultPermissions = []string{"events:read", "events:write", "users:read"}

// MemoryStore keeps the permissions set for users in memory; they are lost on restart. Users
// without set permissions get the default list. Lists go in and out as copies, so callers
// cannot change what is stored.
type MemoryStore struct {
	// mu guards permissions; written by SetPermissions, read by FindPermissions.
	mu          sync.RWMutex
	permissions map[string][]string
}

// NewMemoryStore returns an empty MemoryStore.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{permissions: map[string][]string{}}
}

// FindPermissions returns the permissions set for the user, or the default list.
func (s *MemoryStore) FindPermissions(_ context.Context, userID string) ([]string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if permissions, ok := s.permissions[userID]; ok {
		return slices.Clone(permissions), nil
	}
	return slices.Clone(defaultPermissions), nil
}

// SetPermissions replaces the permissions of the user.
func (s *MemoryStore) SetPermissions(_ context.Context, userID string, permissions []string) error {
	stored := make([]string, len(permissions))
	copy(stored, permissions)
	s.mu.Lock()
	defer s.mu.Unlock()
	s.permissions[userID] = stored
	return nil
}
