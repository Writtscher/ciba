# ciba

Playground for CIBA with Keycloak. Monorepo of three projects, each with its own README.

| Project                                     | Stack                    | Content                                                         |
|---------------------------------------------|--------------------------|-----------------------------------------------------------------|
| [`ciba-keycloak`](ciba-keycloak/)           | Kotlin, Gradle, OpenTofu | Keycloak image with the NATS event listener; realm configuration |
| [`ciba-backend`](ciba-backend/)             | Kotlin, Spring Modulith  | modules `event` (Keycloak events from NATS JetStream in Postgres, `/api/events`), `security` (bearer-token check, user permissions, `/api/me`), `dashboard` (start page) and `config` (caching) |
| [`ciba-dashboard/frontend`](ciba-dashboard/frontend/) | React, TanStack Router | frontend; currently not built or served by the backend |

## Run locally

`docker-compose.yaml` starts Keycloak (http://localhost:8080, admin/admin), Postgres
(`localhost:5432`), NATS with JetStream (`localhost:4222`), Valkey (`localhost:6379`, the cache of
the permissions), the backend `ciba` (http://localhost:8081, built from `ciba-backend`) and Prometheus
(http://localhost:9090), which scrapes `ciba:8081/actuator/prometheus`. Keycloak's image
takes the provider JARs that Gradle built before; the backend image builds itself.

Keycloak and the browser use the issuer `http://localhost:8080`; the backend reaches Keycloak
inside docker-compose as `http://keycloak:8080`.

Postgres holds one database `ciba` with a schema and an owner per project: `keycloak` and `ciba`
(`ciba-backend`), password like the user name. `postgres/init.sql` creates them only when the
volume is empty; after changing it, run `docker compose down -v`.

```bash
(cd ciba-keycloak && ./gradlew build)   # provider JARs for the Keycloak image
docker compose up --build               # Keycloak, Postgres, NATS, Valkey, the backend, Prometheus
(cd ciba-keycloak/terraform/environments/local && terragrunt apply)   # realm ciba
# the backend runs at http://localhost:8081, log in as max.mustermann / 123456
docker compose down -v                  # stop and delete the database, NATS and Prometheus volumes
```

Details are in the README of each project.
