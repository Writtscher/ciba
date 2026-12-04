# ciba-event-service

Go service for the CIBA playground. For now it only starts an HTTP server with a health
endpoint; it will later consume the Keycloak user events that `ciba-keycloak` publishes to NATS
JetStream.

Standard library only (`net/http`, `log/slog`), Go 1.25. On `SIGINT`/`SIGTERM` the server lets
running requests finish for up to 10 seconds.

## Structure

Flat packages named after what they do. Business packages know nothing about HTTP or NATS; the
package that uses another one defines the small interface it needs (e.g. `server.HealthChecker`).

| Path               | Content                                                               |
|--------------------|-----------------------------------------------------------------------|
| `main.go`          | loads the configuration, wires the packages, handles `SIGINT`/`SIGTERM` |
| `internal/config/` | configuration from environment variables                              |
| `internal/health/` | health status of the service                                          |
| `internal/server/` | HTTP server, routes and handlers                                      |

A command-line framework such as [urfave/cli](https://github.com/urfave/cli) with commands in
`cmd/` comes once the service has more than one command.

## Endpoints

| Method and path | Result                          |
|-----------------|---------------------------------|
| `GET /healthz`  | `200` with `{"status":"UP"}`, `503` with `{"status":"DOWN"}` |

## Configuration

| Environment variable | Default | Purpose                  |
|----------------------|---------|--------------------------|
| `PORT`               | `8083`  | Port of the HTTP server  |

## Build and run

```bash
go test ./...                    # run the tests
go run .                         # http://localhost:8083/healthz
docker build -t ciba-event-service .
docker run --rm -p 8083:8083 ciba-event-service
```
