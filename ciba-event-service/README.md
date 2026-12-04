# ciba-event-service

Go service for the CIBA playground. It reads the Keycloak user events that `ciba-keycloak`
publishes to NATS JetStream and stores them in Postgres. An HTTP server offers a health endpoint.

Go 1.27, standard library plus [nats.go](https://github.com/nats-io/nats.go),
[pgx](https://github.com/jackc/pgx) v5, [golang-migrate](https://github.com/golang-migrate/migrate) v4
and [oapi-codegen](https://github.com/oapi-codegen/oapi-codegen) v2 (as `go tool`, with its small
runtime library). On `SIGINT`/`SIGTERM` the server lets
running requests finish for up to 10 seconds.

## Structure

Flat packages named after what they do. Business packages know nothing about HTTP or NATS; the
package that uses another one defines the small interface it needs (e.g. `server.EventsAPI`).

| Path               | Content                                                               |
|--------------------|-----------------------------------------------------------------------|
| `main.go`          | loads the configuration, wires the packages, handles `SIGINT`/`SIGTERM` |
| `api/`             | `openapi.yaml`, the contract of the HTTP API, and the oapi-codegen configuration |
| `internal/api/`    | generated from `api/openapi.yaml`: types and the `StrictServerInterface`; do not edit `api.gen.go` |
| `internal/config/` | configuration from environment variables                              |
| `internal/actuator/` | `HealthService` (down while a contributor, NATS or the database, is unhealthy) and the `Handler` for `/healthz` |
| `internal/events/` | user events: `Consumer` (NATS JetStream) and `Handler` (HTTP API) use the `EventService`, which uses the `EventStore`, the repository of the table `user_event` |
| `internal/store/`  | Postgres: connection pool, migrations (`migrations/`, embedded), health |
| `internal/server/` | HTTP server for the generated API: puts the handlers of `actuator` and `events` together; errors as JSON |

A command-line framework such as [urfave/cli](https://github.com/urfave/cli) with commands in
`cmd/` comes once the service has more than one command.

## User events

- Durable consumer `ciba-event-service` on the stream `KEYCLOAK_EVENTS`, filter
  `keycloak.event.user.>`, explicit ack. After a restart it continues where it stopped; a new
  consumer starts with the oldest stored event.
- Every event is stored in the table `user_event` and logged as `user event stored` with ID, type,
  realm, client, user, event time and, if set, the error; then acknowledged. An event that is
  already stored (same ID, e.g. redelivered) is left unchanged.
- An event that cannot be stored is not acknowledged (`user event not stored, redelivering`);
  JetStream delivers it again after 5 seconds, until the database is back.
- A message that is no valid JSON is logged as `user event not readable, dropped` and terminated,
  so JetStream does not deliver it again.
- NATS being down does not stop the service: it starts anyway, keeps reconnecting and sets up the
  consumer as soon as the stream exists (retry every 5 seconds). Meanwhile `/healthz` answers `503`.

## Database

Schema `events` of the database `ciba`, owned by the user `events` (see the monorepo's
`docker-compose.yaml`). On start the service applies the migrations from `internal/store/migrations/`
with golang-migrate (table `schema_migrations`) and stops with an error if the database is not
reachable. Afterwards the database being down does not stop it: `/healthz` answers `503` and events
are redelivered.

Add a migration as the next numbered pair `00000N_<what>.up.sql` and `.down.sql`; never change an
applied one.

| Column        | Content                                      |
|---------------|----------------------------------------------|
| `id`          | event ID, primary key                        |
| `time`        | event time                                   |
| `type`        | e.g. `LOGIN`, `LOGIN_ERROR`                  |
| `realm_id`, `realm_name`, `client_id`, `user_id`, `session_id`, `ip_address`, `error` | as in the event, `NULL` if missing |
| `details`     | `jsonb`                                      |
| `received_at` | when the service stored it                   |

## Endpoints

API-first: change `api/openapi.yaml` first, then regenerate with `go generate ./...` and implement
the new methods of `api.StrictServerInterface` in the `Handler` of the business package (e.g.
`internal/events/handler.go`).

| Method and path | Result                          |
|-----------------|---------------------------------|
| `GET /healthz`  | `200` with `{"status":"UP"}`; `503` with `{"status":"DOWN"}` while NATS is not connected or the database does not answer |
| `GET /api/events?realm=<name>&days=<n>` | `200` with the user events of the realm from the last `n` days (default 7, at most 90) by event time, newest first, at most 1000; `400` with `{"message":…}` if `realm` is missing or `days` is out of range; `500` if the database fails |

## Configuration

| Environment variable | Default | Purpose                  |
|----------------------|---------|--------------------------|
| `PORT`               | `8083`  | Port of the HTTP server  |
| `NATS_URL`           | `nats://localhost:4222` | NATS server |
| `NATS_STREAM`        | `KEYCLOAK_EVENTS`       | JetStream stream with the events |
| `NATS_CONSUMER`      | `ciba-event-service`    | Name of the durable consumer |
| `DATABASE_URL`       | `postgres://events:events@localhost:5432/ciba?search_path=events` | Postgres connection |

## Build and run

Start Postgres, NATS and Keycloak with `docker compose up --build` in the monorepo root (see
`ciba-keycloak/README.md`), then:

```bash
go generate ./...                # regenerate internal/api from api/openapi.yaml
make test                        # go test ./...; the `EventStore` tests start Postgres with Testcontainers (skipped without Docker)
go run .                         # http://localhost:8083/healthz, http://localhost:8083/api/events?realm=ciba
make image                       # Linux binary in build/, then the image ciba-event-service
docker run --rm --name ciba-event-service --network ciba_default -p 8083:8083 \
  -e NATS_URL=nats://nats:4222 \
  -e DATABASE_URL='postgres://events:events@postgres:5432/ciba?search_path=events' ciba-event-service
```

Go builds the binary before Docker (`make build`, `CGO_ENABLED=0 GOOS=linux`, architecture of the
machine); the `Dockerfile` only copies `build/ciba-event-service`. Run `make build` first, otherwise
the image has no or an outdated binary. For another architecture: `make image GOARCH=amd64`.
The container joins the network `ciba_default` of Docker Compose to reach NATS and Postgres by name.
