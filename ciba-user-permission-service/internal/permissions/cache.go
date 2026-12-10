package permissions

import (
	"context"
	"log/slog"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

const (
	resultHit   = "hit"
	resultMiss  = "miss"
	resultError = "error"
)

// permissionCache keeps the permissions of users between requests.
type permissionCache interface {
	Get(ctx context.Context, userID string) ([]string, bool, error)
	Set(ctx context.Context, userID string, permissions []string) error
	Delete(ctx context.Context, userID string) error
}

// CachedStore reads the permissions through a cache in front of another store. A failing cache
// only costs the cache: the permissions are then read from the store.
type CachedStore struct {
	store    permissionStore
	cache    permissionCache
	requests *prometheus.CounterVec
}

// NewCachedStore returns a CachedStore that puts cache in front of store and registers its
// metrics in registerer.
func NewCachedStore(
	store permissionStore,
	cache permissionCache,
	registerer prometheus.Registerer,
) *CachedStore {
	requests := promauto.With(registerer).NewCounterVec(
		prometheus.CounterOpts{
			Name: "ciba_user_permission_service_cache_requests_total",
			Help: "Cache calls: hit or miss of a read, error of any failed read or write.",
		},
		[]string{"result"},
	)
	return &CachedStore{store: store, cache: cache, requests: requests}
}

// FindPermissions returns the cached permissions of the user, or reads them from the store and
// caches them. Errors of the store are returned, errors of the cache are only logged.
func (s *CachedStore) FindPermissions(ctx context.Context, userID string) ([]string, error) {
	permissions, found, err := s.cache.Get(ctx, userID)
	switch {
	case err != nil:
		s.cacheFailed(ctx, "permissions not read from cache", userID, err)
	case found:
		s.requests.WithLabelValues(resultHit).Inc()
		return permissions, nil
	default:
		s.requests.WithLabelValues(resultMiss).Inc()
	}

	permissions, err = s.store.FindPermissions(ctx, userID)
	if err != nil {
		return nil, err
	}
	if err := s.cache.Set(ctx, userID, permissions); err != nil {
		s.cacheFailed(ctx, "permissions not written to cache", userID, err)
	}
	return permissions, nil
}

// SetPermissions writes the permissions to the store, then to the cache. If the cache cannot be
// written, its entry is deleted, so it does not keep answering with the old permissions.
func (s *CachedStore) SetPermissions(
	ctx context.Context,
	userID string,
	permissions []string,
) error {
	if err := s.store.SetPermissions(ctx, userID, permissions); err != nil {
		return err
	}
	if err := s.cache.Set(ctx, userID, permissions); err != nil {
		s.cacheFailed(ctx, "permissions not written to cache", userID, err)
		if err := s.cache.Delete(ctx, userID); err != nil {
			s.cacheFailed(ctx, "old permissions not deleted from cache", userID, err)
		}
	}
	return nil
}

func (s *CachedStore) cacheFailed(ctx context.Context, msg, userID string, err error) {
	s.requests.WithLabelValues(resultError).Inc()
	slog.WarnContext(ctx, msg, "userId", userID, "error", err)
}
