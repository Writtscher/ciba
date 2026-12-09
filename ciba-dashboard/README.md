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

```bash
docker build -t ciba-dashboard .
docker run --rm -p 8081:8081 ciba-dashboard   # http://localhost:8081
```
