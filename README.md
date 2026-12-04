# ciba

Playground for agent logins with CIBA in Keycloak: an agent logs in as a customer only after the
customer approves. Monorepo of three projects, each with its own build and README.

| Project                                     | Stack                    | Content                                                         |
|---------------------------------------------|--------------------------|-----------------------------------------------------------------|
| [`ciba-keycloak`](ciba-keycloak/)           | Kotlin, Gradle, OpenTofu | Keycloak image with the CIBA SPIs and the NATS event listener; realm configuration |
| [`ciba-dashboard`](ciba-dashboard/)                       | Kotlin, Spring Boot      | web app for agent and customer, approves CIBA requests          |
| [`ciba-event-service`](ciba-event-service/) | Go                       | reads the Keycloak user events from NATS JetStream and logs them |

## Run locally

`docker-compose.yaml` starts the infrastructure: Keycloak (http://localhost:8080, admin/admin),
Postgres and NATS with JetStream (`localhost:4222`). Keycloak's image takes the provider JARs that
Gradle built before.

```bash
(cd ciba-keycloak && ./gradlew build)   # provider JARs for the Keycloak image
docker compose up --build               # Keycloak, Postgres, NATS
(cd ciba-keycloak/terraform/environments/local && terragrunt apply)   # realm ciba
(cd ciba-dashboard && ./gradlew bootRun)       # http://localhost:8081
(cd ciba-event-service && go run .)     # http://localhost:8083/healthz
docker compose down -v                  # stop and delete the database and NATS volumes
```

Details are in the README of each project.
