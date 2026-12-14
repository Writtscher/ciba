# ciba

Playground for CIBA with Keycloak. Monorepo of five projects, each with its own build and README.

| Project                                     | Stack                    | Content                                                         |
|---------------------------------------------|--------------------------|-----------------------------------------------------------------|
| [`ciba-keycloak`](ciba-keycloak/)           | Kotlin, Gradle, OpenTofu | Keycloak image with the NATS event listener; realm configuration |
| [`ciba-dashboard`](ciba-dashboard/)                       | Kotlin, Spring Boot      | serves the frontend (`index.html`), frontend not built yet      |
| [`ciba-event-service`](ciba-event-service/) | Go                       | stores the Keycloak user events from NATS JetStream in Postgres, serves them at `/api/events` |
| [`ciba-user-permission-service`](ciba-user-permission-service/) | Go | reads and sets the permissions of a user over gRPC (`PermissionService`), in memory with a Valkey cache |
| [`ciba-protobuf`](ciba-protobuf/) | Protobuf, buf, Gradle | gRPC schemas (`PermissionService`) and the Go and Kotlin code generated from them |

## Run locally

`docker-compose.yaml` starts Keycloak (http://localhost:8080, admin/admin), Postgres
(`localhost:5432`), NATS with JetStream (`localhost:4222`), Valkey (`localhost:6379`, the cache of
the `ciba-user-permission-service` and the session store of the dashboard), the `ciba-event-service`
(http://localhost:8083), the `ciba-user-permission-service` (gRPC on `localhost:9082`, HTTP on http://localhost:8082)
and Prometheus (http://localhost:9090), which scrapes the metrics of the Go services and of the
dashboard on the host (`host.docker.internal:8081`). Keycloak's image takes the provider JARs that
Gradle built before; the images of the Go services build their binary themselves.

The `ciba-dashboard` runs on the host with `./gradlew bootRun` (http://localhost:8081), not in
docker-compose: the browser and the dashboard must reach Keycloak under the same issuer
`http://localhost:8080`.

Postgres holds one database `ciba` with a schema and an owner per project: `keycloak` and `events`
(`ciba-event-service`), password like the user name. `postgres/init.sql` creates them only when the
volume is empty; after changing it, run `docker compose down -v`.

```bash
(cd ciba-keycloak && ./gradlew build)   # provider JARs for the Keycloak image
docker compose up --build               # Keycloak, Postgres, NATS, Valkey, the Go services, Prometheus
(cd ciba-keycloak/terraform/environments/local && terragrunt apply)   # realm ciba
(cd ciba-dashboard && ./gradlew bootRun)   # http://localhost:8081, log in as max.mustermann / 123456
docker compose down -v                  # stop and delete the database, NATS and Prometheus volumes
```

Details are in the README of each project.
