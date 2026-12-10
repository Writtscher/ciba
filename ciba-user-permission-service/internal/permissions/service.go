package permissions

import (
	"context"
	"fmt"
	"slices"
)

// permissionStore is the store the service reads and writes the permissions in.
type permissionStore interface {
	FindPermissions(ctx context.Context, userID string) ([]string, error)
	SetPermissions(ctx context.Context, userID string, permissions []string) error
}

// Service finds and sets the permissions of users.
type Service struct {
	store permissionStore
}

// NewService returns a Service that reads and writes the permissions in store.
func NewService(store permissionStore) *Service {
	return &Service{store: store}
}

// FindPermissions returns the permissions of the user with userID.
func (s *Service) FindPermissions(ctx context.Context, userID string) ([]string, error) {
	permissions, err := s.store.FindPermissions(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("find permissions of user %s: %w", userID, err)
	}
	return permissions, nil
}

// SetPermissions replaces the permissions of the user with userID and returns what was stored:
// the list without duplicates, in the order of their first occurrence.
func (s *Service) SetPermissions(
	ctx context.Context,
	userID string,
	permissions []string,
) ([]string, error) {
	unique := withoutDuplicates(permissions)
	if err := s.store.SetPermissions(ctx, userID, unique); err != nil {
		return nil, fmt.Errorf("set permissions of user %s: %w", userID, err)
	}
	return unique, nil
}

func withoutDuplicates(permissions []string) []string {
	unique := make([]string, 0, len(permissions))
	for _, permission := range permissions {
		if !slices.Contains(unique, permission) {
			unique = append(unique, permission)
		}
	}
	return unique
}
