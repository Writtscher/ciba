package permissions

import (
	"context"
	"fmt"
)

// permissionFinder is the store the service reads the permissions from.
type permissionFinder interface {
	FindPermissions(ctx context.Context, userID string) ([]string, error)
}

// Service finds the permissions of users.
type Service struct {
	store permissionFinder
}

// NewService returns a Service that reads the permissions from store.
func NewService(store permissionFinder) *Service {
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
