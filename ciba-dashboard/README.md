# ciba-dashboard

Spring Boot service (Kotlin, Gradle) for the CIBA playground. It serves a React frontend
(`frontend/`, Vite, file-based routing with TanStack Router, MUI components, built as a static SPA): the start page `/` forwards to
`index.html`.

## Frontend

`./gradlew build` runs `pnpm install` and `pnpm build` in `frontend/` and packs the output into the
JAR under `static/`. Gradle downloads Node.js and pnpm itself (plugin `com.github.node-gradle.node`),
so neither has to be installed for the build.

For frontend work with hot reload (needs a local Node.js >= 22.17 and pnpm):

```bash
cd frontend
pnpm install
pnpm dev     # http://localhost:5173
pnpm dev:mocked  # same, but msw answers /api/* from src/testing/mocks/handlers.ts, no backend needed
pnpm check   # generate the route tree, then type check with tsc
pnpm lint    # oxfmt and oxlint
pnpm test    # Vitest, components in headless Chromium
pnpm format  # fix the formatting
```

Before the first `pnpm test`, install the browser once: `pnpm exec playwright install chromium`.
`./gradlew check` runs `pnpm lint`, `pnpm check` and `pnpm test` too and installs the browser
itself. Routes are files in `src/app/routes/` (`tsr.config.json`); the router plugin generates `src/app/routeTree.gen.ts`
(not committed) on `pnpm dev`, `pnpm build` and `pnpm check`. Server data goes through TanStack
Query; the `QueryClient` is in the router context, so loaders can prefetch. Backend responses
and search params are validated with Zod schemas. oxlint loads the
ESLint plugin `@tanstack/eslint-plugin-query` as a JS plugin.

## Permissions (gRPC)

The dashboard reads permissions from [`ciba-user-permission-service`](../ciba-user-permission-service/README.md)
over gRPC, with [Spring gRPC](https://docs.spring.io/spring-grpc/reference/) (`spring-boot-starter-grpc-client`).
The stubs come from [`ciba-protobuf`](../ciba-protobuf/README.md), which `settings.gradle.kts`
includes as a build (`includeBuild("../ciba-protobuf")`).

The code follows the hexagonal architecture: the controller in `adapter/inbound/web` calls the
use case `GetPermissionsUseCase` (`application/port/inbound`), which reads through the port
`LoadPermissionsPort` (`application/port/outbound`); `PermissionServiceGrpcAdapter` in
`adapter/outbound/grpc` implements it with a blocking `PermissionService` stub, which
`config/PermissionClientConfig` registers on the channel `permission-service`:

| Property | Default | Description |
|----------|---------|-------------|
| `spring.grpc.client.channel.permission-service.target` | `static://localhost:9082`, or `PERMISSION_SERVICE_TARGET` | Address of the gRPC server of the permission service |

For testing only, `GET /api/test/permissions/{userId}` returns the permissions of a user:

```bash
curl localhost:8081/api/test/permissions/alice   # {"permissions":["users:read"],"userId":"alice"}
```

gRPC errors become HTTP status codes: `INVALID_ARGUMENT` 400, `UNAVAILABLE` 503, any other 502;
the body is the gRPC status description.

## Run locally

```bash
./gradlew bootRun   # http://localhost:8081
```

Actuator exposes `/actuator/health`, `/actuator/info` and `/actuator/prometheus`; the Prometheus of
the local setup scrapes the last one.

## Build

```bash
./gradlew build   # compile and test
```

## Docker image

The `Dockerfile` builds the JAR including the frontend (`./gradlew bootJar`, without tests):

`ciba-protobuf` is a second build context named `protobuf`; `docker compose build ciba-dashboard`
passes it, by hand:

```bash
docker build --build-context protobuf=../ciba-protobuf -t ciba-dashboard .
docker run --rm -p 8081:8081 ciba-dashboard   # http://localhost:8081
```
