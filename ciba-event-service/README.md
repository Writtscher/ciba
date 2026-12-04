# ciba-event-service

Go service for the CIBA playground. It reads the Keycloak user events that `ciba-keycloak`
publishes to NATS JetStream and logs them; it does nothing else with them yet. An HTTP server
offers a health endpoint.

Go 1.25, standard library plus [nats.go](https://github.com/nats-io/nats.go) v1.53 (the last
version for Go 1.25). On `SIGINT`/`SIGTERM` the server lets
running requests finish for up to 10 seconds.

## Structure

Flat packages named after what they do. Business packages know nothing about HTTP or NATS; the
package that uses another one defines the small interface it needs (e.g. `server.HealthChecker`).

| Path               | Content                                                               |
|--------------------|-----------------------------------------------------------------------|
| `main.go`          | loads the configuration, wires the packages, handles `SIGINT`/`SIGTERM` |
| `internal/config/` | configuration from environment variables                              |
| `internal/health/` | health status of the service, down while a contributor is unhealthy   |
| `internal/events/` | NATS JetStream consumer, logs the user events                         |
| `internal/server/` | HTTP server, routes and handlers                                      |

A command-line framework such as [urfave/cli](https://github.com/urfave/cli) with commands in
`cmd/` comes once the service has more than one command.

## User events

- Durable consumer `ciba-event-service` on the stream `KEYCLOAK_EVENTS`, filter
  `keycloak.event.user.>`, explicit ack. After a restart it continues where it stopped; a new
  consumer starts with the oldest stored event.
- Every event is logged as `user event received` with ID, type, realm, client, user, event time
  and, if set, the error; then acknowledged.
- A message that is no valid JSON is logged as `user event not readable, dropped` and terminated,
  so JetStream does not deliver it again.
- NATS being down does not stop the service: it starts anyway, keeps reconnecting and sets up the
  consumer as soon as the stream exists (retry every 5 seconds). Meanwhile `/healthz` answers `503`.

## Endpoints

| Method and path | Result                          |
|-----------------|---------------------------------|
| `GET /healthz`  | `200` with `{"status":"UP"}`; `503` with `{"status":"DOWN"}` while NATS is not connected |

## Configuration

| Environment variable | Default | Purpose                  |
|----------------------|---------|--------------------------|
| `PORT`               | `8083`  | Port of the HTTP server  |
| `NATS_URL`           | `nats://localhost:4222` | NATS server |
| `NATS_STREAM`        | `KEYCLOAK_EVENTS`       | JetStream stream with the events |
| `NATS_CONSUMER`      | `ciba-event-service`    | Name of the durable consumer |

## Build and run

Start NATS and Keycloak with `docker compose up --build` in the monorepo root (see
`ciba-keycloak/README.md`), then:

```bash
go test ./...                    # run the tests
go run .                         # http://localhost:8083/healthz
docker build -t ciba-event-service .
docker run --rm -p 8083:8083 -e NATS_URL=nats://host.docker.internal:4222 ciba-event-service
```
