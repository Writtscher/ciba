# ciba

Playground for CIBA with Keycloak. Monorepo of three projects, each with its own build and README.

| Project                                     | Stack                    | Content                                                         |
|---------------------------------------------|--------------------------|-----------------------------------------------------------------|
| [`ciba-keycloak`](ciba-keycloak/)           | Kotlin, Gradle, OpenTofu | Keycloak image with the NATS event listener; realm configuration |
| [`ciba-dashboard`](ciba-dashboard/)                       | Kotlin, Spring Boot      | serves the frontend (`index.html`), frontend not built yet      |
| [`ciba-event-service`](ciba-event-service/) | Go                       | stores the Keycloak user events from NATS JetStream in Postgres, serves them at `/api/events` |

## Run locally

`docker-compose.yaml` starts the infrastructure: Keycloak (http://localhost:8080, admin/admin),
Postgres (`localhost:5432`) and NATS with JetStream (`localhost:4222`). Keycloak's image takes the
provider JARs that Gradle built before.

Postgres holds one database `ciba` with a schema and an owner per project: `keycloak` and `events`
(`ciba-event-service`), password like the user name. `postgres/init.sql` creates them only when the
volume is empty; after changing it, run `docker compose down -v`.

```bash
(cd ciba-keycloak && ./gradlew build)   # provider JARs for the Keycloak image
docker compose up --build               # Keycloak, Postgres, NATS
(cd ciba-keycloak/terraform/environments/local && terragrunt apply)   # realm ciba
(cd ciba-dashboard && ./gradlew bootRun)       # http://localhost:8081
(cd ciba-event-service && go run .)     # http://localhost:8083/healthz
docker compose down -v                  # stop and delete the database and NATS volumes
```

Details are in the README of each project.
