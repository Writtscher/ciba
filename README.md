# ciba

Playground for CIBA with Keycloak. Monorepo of three projects, each with its own build and README.

| Project                                     | Stack                    | Content                                                         |
|---------------------------------------------|--------------------------|-----------------------------------------------------------------|
| [`ciba-keycloak`](ciba-keycloak/)           | Kotlin, Gradle, OpenTofu | Keycloak image with the NATS event listener; realm configuration |
| [`ciba-dashboard`](ciba-dashboard/)                       | Kotlin, Spring Boot      | serves the frontend (`index.html`), frontend not built yet      |
| [`ciba-event-service`](ciba-event-service/) | Go                       | stores the Keycloak user events from NATS JetStream in Postgres, serves them at `/api/events` |

## Run locally

`docker-compose.yaml` starts Keycloak (http://localhost:8080, admin/admin), Postgres
(`localhost:5432`), NATS with JetStream (`localhost:4222`), the `ciba-event-service`
(http://localhost:8083), the `ciba-dashboard` (http://localhost:8081) and Prometheus
(http://localhost:9090), which scrapes the metrics of the event service and the dashboard. Keycloak's image takes
the provider JARs that Gradle built before; the images of the event service and the dashboard
build their binary or JAR themselves.

Postgres holds one database `ciba` with a schema and an owner per project: `keycloak` and `events`
(`ciba-event-service`), password like the user name. `postgres/init.sql` creates them only when the
volume is empty; after changing it, run `docker compose down -v`.

```bash
(cd ciba-keycloak && ./gradlew build)   # provider JARs for the Keycloak image
docker compose up --build               # Keycloak, Postgres, NATS, ciba-event-service, ciba-dashboard, Prometheus
(cd ciba-keycloak/terraform/environments/local && terragrunt apply)   # realm ciba
docker compose down -v                  # stop and delete the database, NATS and Prometheus volumes
```

Details are in the README of each project.
