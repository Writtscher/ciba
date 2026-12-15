# ciba

Playground for CIBA with Keycloak. Monorepo of three projects, each with its own README.

| Project                                     | Stack                    | Content                                                         |
|---------------------------------------------|--------------------------|-----------------------------------------------------------------|
| [`ciba-keycloak`](ciba-keycloak/)           | Kotlin, Gradle, OpenTofu | Keycloak image with the NATS event listener; realm configuration |
| [`ciba-backend`](ciba-backend/)             | Kotlin, Spring Modulith  | modules `permission`, `event` (Keycloak events from NATS JetStream in Postgres, `/api/events`) and `dashboard` (login, `/api/me`) |
| [`ciba-dashboard/frontend`](ciba-dashboard/frontend/) | React, TanStack Router | frontend; currently not built or served by the backend |

## Run locally

`docker-compose.yaml` starts Keycloak (http://localhost:8080, admin/admin), Postgres
(`localhost:5432`), NATS with JetStream (`localhost:4222`), Valkey (`localhost:6379`, the cache of
the permissions and the session store), the `ciba-backend` (http://localhost:8081) and Prometheus
(http://localhost:9090), which scrapes `ciba-backend:8081/actuator/prometheus`. Keycloak's image
takes the provider JARs that Gradle built before; the backend image builds itself.

Keycloak and the browser use the issuer `http://localhost:8080`; the backend reaches Keycloak
inside docker-compose as `http://keycloak:8080`.

Liquibase also accepts an existing `events.user_event` from the old Go service, so no
`docker compose down -v` is needed for it.

Postgres holds one database `ciba` with a schema and an owner per project: `keycloak` and `events`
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
