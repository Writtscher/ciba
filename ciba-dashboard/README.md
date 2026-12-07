# ciba-dashboard

Spring Boot service (Kotlin, Gradle) for the CIBA playground. It will serve a frontend: the
start page `/` forwards to `index.html`, which is not part of the service yet.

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

The `Dockerfile` builds the JAR inside the image (`./gradlew bootJar`, without tests):

```bash
docker build -t ciba-dashboard .
docker run --rm -p 8081:8081 ciba-dashboard   # http://localhost:8081
```
