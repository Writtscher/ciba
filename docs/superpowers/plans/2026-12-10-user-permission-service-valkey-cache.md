# Valkey cache for ciba-user-permission-service Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Cache the permissions of a user in Valkey in front of the static store.

**Architecture:** `permissions.CachedStore` (file `internal/permissions/cache.go`) decorates the
`StaticStore` and talks to a small `permissionCache` interface; `cache.Valkey` implements it with
valkey-go and creates its client lazily so the service starts without Valkey.

**Tech Stack:** Go 1.27, `github.com/valkey-io/valkey-go` v1.0.80, Testcontainers `modules/valkey` v0.45.0.

**Spec:** `docs/superpowers/specs/2026-12-10-user-permission-service-design.md`, section "Addendum".

## Global Constraints
- Key `permissions:<userId>`, value JSON array, no expiry.
- Cache errors never fail a request; store errors are returned unchanged and nothing is cached.
- `VALKEY_ADDR` default `localhost:6379`, `CACHE_TIMEOUT` default `200ms`.
- Metric `ciba_user_permission_service_cache_requests_total{result}`; `result` is `hit`, `miss`
  (get calls) or `error` (any failed get or set).
- Valkey does not count for `/healthz`.
- Go rules from `go-conventions`.

## Review Focus
1. Valkey down at start → service starts, endpoint answers `200` from the store (main + lazy client; smoke test).
2. Valkey hangs → a request waits at most `CACHE_TIMEOUT` per call (Valkey test with a short timeout against a closed port).
3. Empty list round trip → `[]`, not `null` and not a miss (Valkey container test).
4. Cached slice cannot be mutated across requests (JSON decoding returns a fresh slice each time; container test reads twice).
5. Invalid JSON in Valkey → error, falls back to the store (Valkey container test).

---

### Task 1: CachedStore

**Files:** Create `internal/permissions/cache.go`, `internal/permissions/cache_test.go`

**Interfaces:**
- Consumes: `permissionFinder` (store.go/service.go).
- Produces: `NewCachedStore(store permissionFinder, cache permissionCache, registerer prometheus.Registerer) *CachedStore`;
  `permissionCache` with `Get(ctx, userID string) ([]string, bool, error)` and `Set(ctx, userID string, permissions []string) error`.

- [ ] **Step 1: failing tests** `cache_test.go`: stub cache (map + get/set errors, records sets),
  stub store counting calls. Cases: hit (store not called, result from cache, `hit` = 1);
  miss (store called, cache set with the store result, `miss` = 1); get error (store result, `error` = 1);
  set error (store result, no error returned, `error` = 1); store error (error returned with `errors.Is`, nothing set).
  Counter checked with `testutil.ToFloat64(cached.requests.WithLabelValues(...))`.
- [ ] **Step 2:** `go test ./internal/permissions` → FAIL (undefined `NewCachedStore`).
- [ ] **Step 3: implement** `cache.go`:

```go
package permissions

// permissionCache keeps the permissions of users between requests.
type permissionCache interface {
	Get(ctx context.Context, userID string) ([]string, bool, error)
	Set(ctx context.Context, userID string, permissions []string) error
}

// CachedStore reads the permissions through a cache in front of another store. A failing cache
// only costs the cache: the permissions are then read from the store.
type CachedStore struct {
	store    permissionFinder
	cache    permissionCache
	requests *prometheus.CounterVec
}

func NewCachedStore(store permissionFinder, cache permissionCache, registerer prometheus.Registerer) *CachedStore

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
```
  `cacheFailed` increments `error` and logs `slog.WarnContext` with `userId` and `error`.
- [ ] **Step 4:** `go test -race ./internal/permissions` → PASS. Commit `feat(user-permission-service): cache permissions in front of the store`.

### Task 2: Valkey cache

**Files:** Create `internal/cache/valkey.go`, `internal/cache/valkey_test.go`

**Interfaces:**
- Produces: `cache.NewValkey(addr string, timeout time.Duration) *Valkey`, `(*Valkey).Get`, `(*Valkey).Set` (signatures as `permissionCache`), `(*Valkey).Close()`.

- [ ] **Step 1: failing tests** `valkey_test.go` (Testcontainers, `testcontainers.SkipIfProviderIsNotHealthy(t)`,
  one container per test like the event service): miss → `found == false`; `Set` then `Get` → same list;
  empty list → `[]string{}` and `found == true`; invalid JSON put under `permissions:alice` with a raw client → error;
  Valkey not reachable (`127.0.0.1:1`, 50ms) → `Get` returns an error, no panic, within 1s.
- [ ] **Step 2:** `go test ./internal/cache` → FAIL (undefined).
- [ ] **Step 3: implement** `valkey.go`: struct with `addr`, `timeout`, `mu sync.Mutex`, `client valkey.Client`
  (guarded by `mu`, written once on first successful connect); `client()` creates it with
  `valkey.NewClient(valkey.ClientOption{InitAddress: []string{addr}, Dialer: net.Dialer{Timeout: timeout}})`;
  `Get` uses `GET permissions:<id>`, `valkey.IsValkeyNil(err)` → miss, `json.Unmarshal` into a non-nil slice;
  `Set` uses `SET` with `json.Marshal`; every call under `context.WithTimeout(ctx, timeout)`; `Close` closes a created client.
- [ ] **Step 4:** `go test -race ./internal/cache` → PASS (needs Docker). Commit `feat(user-permission-service): add valkey cache`.

### Task 3: Wiring, compose and docs

**Files:** Modify `internal/config/config.go` + test, `main.go`, `docker-compose.yaml`, `ciba-user-permission-service/README.md`, `README.md`, `AGENTS.md`

- [ ] **Step 1: failing test** in `config_test.go`: defaults `ValkeyAddr == "localhost:6379"`, `CacheTimeout == 200*time.Millisecond`;
  env `VALKEY_ADDR`, `CACHE_TIMEOUT=1s` read; an invalid `CACHE_TIMEOUT` falls back to the default.
- [ ] **Step 2:** implement `Config.ValkeyAddr string`, `Config.CacheTimeout time.Duration` (`time.ParseDuration`, fallback on error with `slog.Warn`).
- [ ] **Step 3:** `main.go`: `valkeyCache := cache.NewValkey(cfg.ValkeyAddr, cfg.CacheTimeout)`, `defer valkeyCache.Close()`,
  `permissions.NewService(permissions.NewCachedStore(permissions.NewStaticStore(), valkeyCache, registry))`.
- [ ] **Step 4:** compose: service `valkey` (`valkey/valkey:8-alpine`, `6379:6379`, healthcheck `valkey-cli ping`);
  permission service `environment: VALKEY_ADDR: valkey:6379`, `depends_on: valkey: condition: service_started`.
- [ ] **Step 5:** docs: service README (structure, cache section, config, metric, tests need Docker), root README (Valkey in run locally), AGENTS.md (permission service tests need Docker).
- [ ] **Step 6:** `make test`, `gofmt -l .`, `go vet ./...`, `go test -race ./...`, `make build`, `docker compose config -q`;
  smoke: run without Valkey → `200`; with `docker compose up -d valkey` → second request is a `hit` in `/metrics`.
  Commit `feat(user-permission-service): wire valkey cache and add it to docker compose`.
