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

The code follows the hexagonal architecture: `PermissionOidcUserService` in `adapter/inbound/security` calls the
use case `GetPermissionsUseCase` (`application/port/inbound`), which reads through the port
`LoadPermissionsPort` (`application/port/outbound`); `PermissionServiceGrpcAdapter` in
`adapter/outbound/grpc` implements it with a blocking `PermissionService` stub, which
`config/PermissionClientConfig` registers on the channel `permission-service`:

| Property | Default | Description |
|----------|---------|-------------|
| `spring.grpc.client.channel.permission-service.target` | `static://localhost:9082`, or `PERMISSION_SERVICE_TARGET` | Address of the gRPC server of the permission service |
| `ciba.permission-service.resilience.timeout` | `2s` | gRPC deadline of each attempt |
| `ciba.permission-service.resilience.retry.max-attempts` | `3` | attempts including the first |
| `ciba.permission-service.resilience.retry.initial-wait` | `200ms` | wait before the first retry, doubled for each further one |
| `ciba.permission-service.resilience.circuit-breaker.failure-rate-threshold` | `50` | failure rate in percent that opens the circuit breaker |
| `ciba.permission-service.resilience.circuit-breaker.sliding-window-size` | `10` | last calls the failure rate is computed from (also the minimum number of calls) |
| `ciba.permission-service.resilience.circuit-breaker.wait-duration-in-open-state` | `30s` | time the circuit breaker stays open before it lets test calls through |

The call is guarded with [Resilience4j](https://resilience4j.readme.io/) (core modules, set up in
`config/PermissionServiceClientConfig`): a retry wraps a circuit breaker, each attempt has a
deadline. Only `UNAVAILABLE` and `DEADLINE_EXCEEDED` are retried; `INVALID_ARGUMENT` does not count
as a failure of the circuit breaker. While the circuit breaker is open, the lookup fails at once
and the login with it. The metrics `resilience4j_circuitbreaker_*` and `resilience4j_retry_*`
(name `permission-service`) are on `/actuator/prometheus`.

## Login (OIDC) and session

Every route needs a login with Keycloak (realm `ciba`, client `ciba-dashboard`, see
[`ciba-keycloak`](../ciba-keycloak/README.md)), only `/actuator/health` and `/actuator/prometheus`
stay open. `config/SecurityConfig` sets up Spring Security:

- A browser request without login is redirected to Keycloak (authorization code flow); a request
  to `/api/**` gets `401` instead, so the SPA can react.
- After the login, `PermissionOidcUserService` (`adapter/inbound/security`) asks the permission
  service for the permissions of the user (`sub` of the ID token) and sets them as the user's only
  authorities. If the lookup fails, the login fails.
- The session lives in Valkey (Spring Session, keys under `ciba-dashboard:session`), so a restart
  of the dashboard keeps the user logged in. The permissions are read once per login.
- `POST /logout` ends the session and the Keycloak session (RP-initiated logout). CSRF protection
  uses the cookie `XSRF-TOKEN` and the header `X-XSRF-TOKEN`.

`GET /api/me` returns the logged-in user:

```json
{"email":"max.mustermann@example.com","firstName":"Max","id":"<sub>","lastName":"Mustermann","permissions":["users:read"],"username":"max.mustermann"}
```

| Property | Default | Description |
|----------|---------|-------------|
| `spring.security.oauth2.client.provider.keycloak.issuer-uri` | `http://localhost:8080/realms/ciba`, or `KEYCLOAK_ISSUER_URI` | Issuer of the realm; read on start, so Keycloak must be up |
| `spring.security.oauth2.client.registration.keycloak.client-id` | `ciba-dashboard`, or `KEYCLOAK_CLIENT_ID` | Client ID |
| `spring.security.oauth2.client.registration.keycloak.client-secret` | `ciba-local-secret`, or `KEYCLOAK_CLIENT_SECRET` | Client secret of the local realm |
| `spring.data.redis.host` / `port` | `localhost` / `6379`, or `VALKEY_HOST` / `VALKEY_PORT` | Valkey that holds the sessions |

## Run locally

Needs Keycloak with the realm `ciba`, Valkey and the permission service from the
[local setup](../README.md#run-locally). The dashboard is not part of `docker-compose.yaml`: the
browser and the dashboard must reach Keycloak under the same issuer `http://localhost:8080`.

```bash
./gradlew bootRun   # http://localhost:8081, log in as max.mustermann / 123456
```

Actuator exposes `/actuator/health`, `/actuator/info` and `/actuator/prometheus`; the Prometheus of
the local setup scrapes the last one.

## Build

```bash
./gradlew build   # compile and test
```

## Docker image

The `Dockerfile` builds the JAR including the frontend (`./gradlew bootJar`, without tests):

`ciba-protobuf` is a second build context named `protobuf`:

```bash
docker build --build-context protobuf=../ciba-protobuf -t ciba-dashboard .
```
