# ciba-dashboard

Spring Boot service (Kotlin, Gradle) for the CIBA playground. It serves a SvelteKit frontend
(`frontend/`, built as a static SPA with `adapter-static`): the start page `/` forwards to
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
pnpm check   # type check, fails on warnings
pnpm lint    # Prettier and ESLint
pnpm test    # Vitest, components in headless Chromium
pnpm format  # fix the formatting
```

Before the first `pnpm test`, install the browser once: `pnpm exec playwright install chromium`.
`./gradlew check` runs `pnpm lint`, `pnpm check` and `pnpm test` too and installs the browser
itself. The Svelte compiler runs in runes mode
(`compilerOptions.runes` in `vite.config.ts`).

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
