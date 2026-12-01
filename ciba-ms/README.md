# ciba-ms

Spring Boot service (Kotlin, Gradle) for the CIBA playground. Every page requires a login in
the Keycloak realm `ciba` with the confidential client `ciba` (OIDC authorization code flow).
The start page `/` (Thymeleaf template `index.html`) shows the username of the logged-in user.

## Run locally

1. Start Keycloak with the realm `ciba` from the sibling project `ciba-keycloak`:
   `docker compose up --build` (Keycloak on http://localhost:8080).
2. Start the service: `./gradlew bootRun` (http://localhost:8081).
3. Open http://localhost:8081 and log in, e.g. as `max.mustermann` / `123456`.

## Configuration

| Environment variable | Default                              | Purpose                   |
|----------------------|--------------------------------------|---------------------------|
| `CIBA_ISSUER_URI`    | `http://localhost:8080/realms/ciba`  | Issuer of the realm       |
| `CIBA_CLIENT_SECRET` | `ciba-local-secret`                  | Secret of client `ciba`   |

The default secret is the local value from `ciba-keycloak/config/ciba-realm.yaml`; do not
use it outside local development.

## Build

```bash
./gradlew build   # compile and test
```
