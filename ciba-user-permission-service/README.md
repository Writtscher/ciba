# ciba-user-permission-service

Go service for the CIBA playground. It answers which permissions a user has and lets them be set.
For now the permissions are kept in memory and lost on restart; users without set permissions get
a default list. A gRPC server offers the permissions
([`PermissionService`](../ciba-protobuf/README.md#permissionservice) of `ciba-protobuf`), an HTTP
server the health endpoint and the Prometheus metrics.

Go 1.27, standard library plus [grpc-go](https://grpc.io/docs/languages/go/) with the code
generated in [`ciba-protobuf`](../ciba-protobuf/README.md) (`replace` in `go.mod`), [valkey-go](https://github.com/valkey-io/valkey-go) for the cache and
[client_golang](https://github.com/prometheus/client_golang) for the Prometheus metrics. On
`SIGINT`/`SIGTERM` both servers let running requests and calls finish for up to 10 seconds; if one
server fails, the other is stopped too. The structure
follows [`ciba-event-service`](../ciba-event-service/README.md).

## Structure

| Path                    | Content                                                               |
|-------------------------|-----------------------------------------------------------------------|
| `main.go`               | loads the configuration, wires the packages, runs both servers, handles `SIGINT`/`SIGTERM` |
| `internal/web/`         | JSON responses of the HTTP handlers                                   |
| `internal/config/`      | configuration from environment variables                              |
| `internal/actuator/`    | `HealthService` (no contributors yet, so always up) and the `Handler` for `/healthz` |
| `internal/permissions/` | `GRPCServer` (`PermissionService`) uses the `Service`, which reads through the `CachedStore` (`cache.go`) from and writes through it to the `MemoryStore`; both sit behind a small interface, so a database store can replace the memory one |
| `internal/cache/`       | `Valkey`: the cache of the `CachedStore` in Valkey |
| `internal/server/`      | HTTP server: routes to the handler of `actuator`, serves `/metrics`; gRPC server with server reflection; for both the metrics and the recovery of panics |

## Endpoints

### gRPC (port 9082)

`ciba.permission.v1.PermissionService`, the schema is in
[`ciba-protobuf`](../ciba-protobuf/proto/ciba/permission/v1/permission_service.proto). Server
reflection is on, so [grpcurl](https://github.com/fullstorydev/grpcurl) needs no `.proto` file.
Plaintext, no TLS.

| RPC | Result |
|-----|--------|
| `GetPermissions` | `user_id` and `permissions`: the permissions set for the user, otherwise the default list; `INVALID_ARGUMENT` if `user_id` is blank; `INTERNAL` if the permissions cannot be read |
| `SetPermissions` | replaces the permissions of the user, duplicates removed in order; an empty or missing list removes all, protobuf does not tell them apart; answers with the stored permissions like `GetPermissions`; `INVALID_ARGUMENT` if `user_id` or an entry is blank; `INTERNAL` if they cannot be stored |

A panic in a handler is answered with `INTERNAL`.

### HTTP (port 8082)

| Method and path | Result |
|-----------------|--------|
| `GET /healthz`  | `200` with `{"status":"UP"}` |
| `GET /metrics`  | the Prometheus metrics |

## Cache

`FindPermissions` asks Valkey first (key `permissions:<userId>`, the list as a JSON array). On a
miss it reads the store and writes the result to Valkey. Entries do not expire: setting the
permissions of a user writes the store first, then overwrites the entry in Valkey. If that write
fails, the entry is deleted instead, so Valkey does not keep answering with the old permissions;
the next read fills it from the store. If the store fails, the cache is left unchanged.

The service needs Valkey to start: it connects and sends a `PING` (bounded by `CACHE_TIMEOUT`)
and stops with an error if Valkey is not reachable. Once running, Valkey failing does not stop
it: valkey-go reconnects on its own, and a failing or slow call (bounded by `CACHE_TIMEOUT`) is
logged as a warning, counted as `error`, and the request is answered from the store. Valkey does
not count for `/healthz`.

## Metrics

| Metric | Type | Labels | Meaning |
|---|---|---|---|
| `ciba_user_permission_service_cache_requests_total` | counter | `result`: `hit`, `miss`, `error` | cache reads that hit or missed, and failed cache reads or writes |
| `ciba_user_permission_service_http_requests_total` | counter | `method`, `route`, `code` | HTTP requests; `route` is the pattern of the router, `unmatched` if no pattern matched |
| `ciba_user_permission_service_http_request_duration_seconds` | histogram | `method`, `route` | duration of HTTP requests |
| `ciba_user_permission_service_http_panics_total` | counter | – | panics in HTTP handlers, answered with `500` |
| `ciba_user_permission_service_grpc_requests_total` | counter | `method`, `code` | unary gRPC calls; `method` is the full method name (`/ciba.permission.v1.PermissionService/GetPermissions`), `code` the status code (`OK`, `InvalidArgument`, …) |
| `ciba_user_permission_service_grpc_request_duration_seconds` | histogram | `method` | duration of unary gRPC calls |
| `ciba_user_permission_service_grpc_panics_total` | counter | – | panics in gRPC handlers, answered with `INTERNAL` |
| `go_*`, `process_*` | | | Go runtime and process |

The Prometheus of Docker Compose scrapes the service (`prometheus/prometheus.yml` in the monorepo root).

## Configuration

| Environment variable | Default | Purpose                 |
|----------------------|---------|-------------------------|
| `PORT`               | `8082`  | Port of the HTTP server |
| `GRPC_PORT`          | `9082`  | Port of the gRPC server |
| `VALKEY_ADDR`        | `localhost:6379` | Valkey address |
| `CACHE_TIMEOUT`      | `200ms` | Timeout of a single cache call |

## Build and run

`docker compose up --build` in the monorepo root starts the service with Valkey and the rest of
the playground. For `go run .`, start Valkey with `docker compose up -d valkey`.

```bash
docker compose stop ciba-user-permission-service   # frees ports 8082 and 9082
make generate      # the Go code of ciba-protobuf, needed before go run, go test or the IDE build
make test          # generate, then go test ./...; the Valkey tests start Valkey with Testcontainers (skipped without Docker)
go run .           # gRPC on localhost:9082, HTTP on localhost:8082
grpcurl -plaintext localhost:9082 list
grpcurl -plaintext -d '{"user_id":"alice"}' localhost:9082 ciba.permission.v1.PermissionService/GetPermissions
grpcurl -plaintext -d '{"user_id":"alice","permissions":["users:read"]}' localhost:9082 ciba.permission.v1.PermissionService/SetPermissions
curl localhost:8082/healthz
make build         # Linux binary in build/
make image         # the image ciba-user-permission-service, built by the Dockerfile with ../ciba-protobuf as build context "protobuf"
```
