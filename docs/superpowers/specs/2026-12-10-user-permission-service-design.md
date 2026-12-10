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
