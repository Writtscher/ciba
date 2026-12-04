# ciba-event-service

Go service for the CIBA playground. For now it only starts an HTTP server with a health
endpoint; it will later consume the Keycloak user events that `ciba-keycloak` publishes to NATS
JetStream.

Standard library only (`net/http`, `log/slog`), Go 1.25. The server stops gracefully on
`SIGINT`/`SIGTERM`.

## Endpoints

| Method and path | Result                          |
|-----------------|---------------------------------|
| `GET /healthz`  | `200` with `{"status":"ok"}`    |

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
