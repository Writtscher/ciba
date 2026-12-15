# ciba-backend

Spring Modulith (Kotlin, Spring Boot) für das CIBA-Playground. Ein Deployment mit drei Modulen; sie
ersetzen das frühere Dashboard-Backend, den Event-Service und den User-Permission-Service.

## Module

| Modul        | Aufgabe                                                                                   | API |
|--------------|-------------------------------------------------------------------------------------------|-----|
| `permission` | liest und setzt die Berechtigungen eines Users; In-Memory-Store, Valkey-Cache `permissions` | `GetPermissionsUseCase`, `SetPermissionsUseCase` |
| `event`      | speichert die Keycloak-User-Events aus NATS JetStream in Postgres und liefert sie aus      | `StoreUserEventUseCase`, `FindUserEventsUseCase`, `GET /api/events` |
| `dashboard`  | OIDC-Login gegen Keycloak (Session in Valkey), liefert die Startseite und den User         | `GET /`, `GET /api/me` |

Die Module sprechen nur über die Use-Case-Interfaces im jeweiligen Basis-Package miteinander;
`ModularityTest` prüft das.

## Endpunkte

| Endpunkt                            | Beschreibung                                            |
|-------------------------------------|---------------------------------------------------------|
| `GET /`                             | Startseite (`index.html`); das Frontend wird noch nicht gebaut |
| `GET /api/me`                       | angemeldeter User mit seinen Berechtigungen             |
| `GET /api/events?realm=<r>&days=<n>` | Events des Realms der letzten `n` Tage                  |
| `/actuator/health`, `/actuator/info`, `/actuator/prometheus` | Actuator                  |

## Konfiguration

Quelle ist `src/main/resources/application.yml`; Port `8081`.

| Variable                  | Default                                  | Bedeutung                              |
|---------------------------|------------------------------------------|----------------------------------------|
| `VALKEY_HOST`             | `localhost`                              | Valkey (Cache und Session)             |
| `VALKEY_PORT`             | `6379`                                   | Valkey-Port                            |
| `DATABASE_URL`            | `jdbc:postgresql://localhost:5432/ciba`  | Postgres (Schema `events`)             |
| `DATABASE_USER`           | `events`                                 | Datenbank-User                         |
| `DATABASE_PASSWORD`       | `events`                                 | Datenbank-Passwort                     |
| `KEYCLOAK_PUBLIC_URL`     | `http://localhost:8080`                  | Keycloak-URL, die der Browser erreicht |
| `KEYCLOAK_INTERNAL_URL`   | `http://localhost:8080`                  | Keycloak-URL, die das Backend erreicht |
| `KEYCLOAK_REALM`          | `ciba`                                   | Realm                                  |
| `KEYCLOAK_CLIENT_ID`      | `ciba-dashboard`                         | OIDC-Client                            |
| `KEYCLOAK_CLIENT_SECRET`  | `ciba-local-secret`                      | Secret des Clients                     |
| `NATS_URL`                | `nats://localhost:4222`                  | NATS                                   |
| `NATS_STREAM`             | `KEYCLOAK_EVENTS`                        | JetStream-Stream                       |
| `NATS_CONSUMER`           | `ciba-backend`                           | Name des Consumers                     |

## Starten

```bash
docker compose up -d --build   # komplett, Backend auf http://localhost:8081
```

Oder das Backend auf dem Host, die Infrastruktur aus docker-compose (Keycloak, Postgres, NATS, Valkey):

```bash
docker compose up -d postgres nats valkey keycloak
./gradlew bootRun
```

Der Browser und das Backend müssen Keycloak unter demselben Issuer `http://localhost:8080` erreichen.

## Build und Test

```bash
./gradlew build                                              # Build und alle Tests
./gradlew test --tests 'de.ciba.backend.ModularityTest'      # ein Test
```

Tests mit Postgres, NATS oder Valkey brauchen Docker (Testcontainers).

## Datenbank und Modulith-Doku

Liquibase-Changelog: `src/main/resources/db/changelog/` (neue Changesets anhängen, bestehende nicht ändern).
Der Build erzeugt die Modulith-Dokumentation in `build/spring-modulith-docs`.
