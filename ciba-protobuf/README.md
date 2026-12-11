# ciba-protobuf

The gRPC schemas of the CIBA playground and the code generated from them. For now only the
`PermissionService` of [`ciba-user-permission-service`](../ciba-user-permission-service/README.md),
which serves it; [`ciba-dashboard`](../ciba-dashboard/README.md) calls it.

[buf](https://buf.build) lints the schema, checks it for breaking changes and generates the Go code.
Gradle with the [protobuf plugin](https://github.com/google/protobuf-gradle-plugin) generates the
messages with their Kotlin DSL and the [grpc-java](https://github.com/grpc/grpc-java) stubs; no
coroutines, so a Spring service calls them like any blocking or async Java API. Nothing has to be
installed besides Go and a JDK: buf is a `go tool` of `go.mod`, `protoc-gen-go` and
`protoc-gen-go-grpc` are tools of `gen/go/go.mod`, so they match the runtime the generated code
needs, and Gradle downloads `protoc` and its plugins.

## Structure

| Path | Content |
|------|---------|
| `proto/ciba/permission/v1/permission_service.proto` | `PermissionService`: `GetPermissions`, `SetPermissions` |
| `buf.yaml` | buf module in `proto/`, lint rules `STANDARD`, breaking rules `FILE` |
| `buf.gen.yaml` | generation of the Go code into `gen/go` |
| `go.mod` | the buf tool only |
| `gen/go/` | Go module `ciba-protobuf/gen/go` with the generated code; `gen/go/ciba/` is not committed, `make generate` creates it |
| `build.gradle.kts`, `gradle/` | JAR with the messages, their Kotlin DSL and the grpc-java stubs; generated into `build/`, not committed |

## PermissionService

`ciba.permission.v1.PermissionService` mirrors the REST API of the permission service:

| RPC | Request | Response |
|-----|---------|----------|
| `GetPermissions` | `user_id` | `user_id`, `permissions`: the permissions set for the user, otherwise the default list |
| `SetPermissions` | `user_id`, `permissions` | `user_id`, `permissions`: the stored permissions; duplicates removed in order, an empty list removes all |

Errors are gRPC status codes: `INVALID_ARGUMENT` if `user_id` or an entry of `permissions` is
blank, `INTERNAL` if the permissions cannot be read or stored.

## Build

```bash
make generate   # Go code into gen/go/ciba/
make lint       # buf lint and buf format
make breaking   # breaking changes against main
make build      # lint, generate, go build and go vet in gen/go, ./gradlew build
```

## Use

Go (`ciba-event-service`), after `make generate`:

```
require ciba-protobuf/gen/go v0.0.0
replace ciba-protobuf/gen/go => ../ciba-protobuf/gen/go
```

```go
import permissionv1 "ciba-protobuf/gen/go/ciba/permission/v1"
```

Run `make generate` before `go mod tidy` in `gen/go`, otherwise tidy drops the runtime
dependencies of the generated code.

Kotlin (`ciba-dashboard`): in `settings.gradle.kts` `includeBuild("../ciba-protobuf")`, then
`implementation("ciba:ciba-protobuf")`. Everything is in the package `ciba.permission.v1`: the
client with `PermissionServiceGrpc.newBlockingStub(channel)` (or `newFutureStub`), the server by
extending `PermissionServiceGrpc.PermissionServiceImplBase`, the requests built with the DSL:

```kotlin
val response = stub.getPermissions(getPermissionsRequest { userId = "alice" })
```
