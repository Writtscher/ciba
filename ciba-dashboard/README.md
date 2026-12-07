# ciba-dashboard

Spring Boot service (Kotlin, Gradle) for the CIBA playground. It serves a SvelteKit frontend
(`frontend/`, built as a static SPA with `adapter-static`): the start page `/` forwards to
`index.html`.

## Frontend

`./gradlew build` runs `pnpm install` and `pnpm build` in `frontend/` and packs the output into the
JAR under `static/`. It needs Node.js >= 22.17 and pnpm (`corepack enable`).

For frontend work with hot reload:

```bash
cd frontend
pnpm install
pnpm dev     # http://localhost:5173
pnpm check   # type check
```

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

The `Dockerfile` builds the frontend in a Node stage and then the JAR (`./gradlew bootJar`,
without tests):

```bash
docker build -t ciba-dashboard .
docker run --rm -p 8081:8081 ciba-dashboard   # http://localhost:8081
```
