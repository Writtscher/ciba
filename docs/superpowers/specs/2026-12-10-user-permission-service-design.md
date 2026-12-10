# ciba-user-permission-service — Design

## Goal
A small Go service that returns the permissions of a user for a given user ID. First iteration:
every user gets the same static list. Persisting permissions comes later.

## Structure
Modelled on `ciba-event-service`, without database and NATS:

```
ciba-user-permission-service/
  main.go                 load config, wire packages, run the server until SIGINT/SIGTERM
  generate.go             go:generate for swag
  internal/config/        PORT (default 8082)
  internal/server/        router, recover and metrics middleware (taken from the event service)
  internal/actuator/      health service and /healthz handler, no contributors
  internal/web/           JSON and error helpers (taken from the event service)
  internal/permissions/
    store.go              StaticStore: returns the same fixed list for every user
    service.go            Service.FindPermissions(ctx, userID) via a store interface
    handler.go            HTTP handler with swag comments
  Makefile, Dockerfile, .dockerignore, .gitignore, README.md, go.mod
```

The store sits behind an interface (`permissionFinder`) so that a Postgres implementation can
replace `StaticStore` later without changing service or handler.

## API
`GET /api/users/{userId}/permissions`

- `200` `{"userId":"<id>","permissions":["events:read","events:write","users:read"]}`
- every non-empty user ID gets the same static list
- `400` (`web.Error`) if `userId` is empty or only whitespace
- `500` (`web.Error`) if the store fails (not possible with the static store, but wired)

## Operations
Same operational routes as the event service:
- Health: `GET /healthz` always `UP` (no contributors yet).
- Metrics: `GET /metrics` with Go/process collectors and the HTTP request metrics of
  `internal/server`, prefixed `ciba_user_permission_service_`.
- Swagger UI: `GET /swagger/`.
- `docker-compose.yaml` gets a `ciba-user-permission-service` entry on port 8082,
  `prometheus/prometheus.yaml` a scrape job; the root README and AGENTS.md list the project and
  its verify commands.

## Testing
- `permissions`: handler tests with `httptest` (200 with list, 400 on blank id, 500 on store
  error), service test, store test.
- `server`, `actuator`, `config`: tests carried over and adapted.
- Verify: `make build`, `make test`, `gofmt -l .`, `go vet ./...`.

## Out of scope
Persistence, per-user permissions, authentication of the caller.

## Addendum: Valkey cache for FindPermissions (2026-12-10)

### Goal
`FindPermissions` caches the permissions of a user in Valkey. Entries do not expire; they are
removed when the permissions of the user change (next iteration, out of scope here).

### Components
- `internal/permissions/cache.go`: `CachedStore` wraps another `permissionFinder` (the
  `StaticStore`). It uses a cache only through a small interface defined there:
  `Get(ctx, userID) ([]string, bool, error)` and `Set(ctx, userID string, permissions []string) error`.
  - hit: return the cached list
  - miss: read from the wrapped store, write the result to the cache, return it
  - cache error on get or set: log a warning, count it, continue without the cache (the request
    still answers `200`)
  - store error: returned unchanged, nothing is cached
- `internal/cache/valkey.go`: `Valkey` implements the interface with
  `github.com/valkey-io/valkey-go` v1.0.80. Key `permissions:<userId>`, value the list as a JSON
  array, no expiry. Every call is bounded by a timeout (`CACHE_TIMEOUT`, default `200ms`) so a
  hanging Valkey does not block the endpoint. `Close()` is called from `main`.
- `main`: the service starts even if Valkey is not reachable. `valkey.NewClient` connects at
  once and fails without Valkey, so `cache.Valkey` creates the client lazily on first use
  (guarded by a mutex); while that fails, every call returns an error and `CachedStore` falls
  back to the store. Once created, valkey-go reconnects on its own.

### Configuration
| Variable | Default | Purpose |
|---|---|---|
| `VALKEY_ADDR` | `localhost:6379` | Valkey address |
| `CACHE_TIMEOUT` | `200ms` | timeout of a single cache call |

### Health and metrics
- Valkey does not count for `/healthz`.
- `ciba_user_permission_service_cache_requests_total{result="hit|miss|error"}`.

### Docker Compose
- Service `valkey`, image `valkey/valkey:8-alpine`, port `6379`, healthcheck `valkey-cli ping`.
- `ciba-user-permission-service` gets `VALKEY_ADDR: valkey:6379` and
  `depends_on: valkey: condition: service_started`.

### Testing
- `CachedStore` with stubs: hit, miss (store read, cache written), get error (fallback to the
  store), set error (still the correct answer), store error (returned, nothing cached).
- `cache.Valkey` against a real Valkey with Testcontainers (`modules/valkey`), skipped without
  Docker, like the Postgres store tests of the event service: miss, set then get, `[]` round trip.
