# ciba

Spring Modulith (Kotlin, Spring Boot) für das CIBA-Playground. Ein Deployment mit den Modulen `event`, `dashboard`, `security` und `config`; sie
ersetzen das frühere Dashboard-Backend, den Event-Service und den User-Permission-Service.

## Module

| Modul        | Aufgabe                                                                                   | API |
|--------------|-------------------------------------------------------------------------------------------|-----|
| `event`      | speichert die Keycloak-User-Events aus NATS JetStream in Postgres und liefert sie aus      | `StoreUserEventUseCase`, `FindUserEventsUseCase`, `GET /api/events` |
| `dashboard`  | liefert die Startseite (Frontend)                                                          | `GET /` |
| `security`   | OIDC-Client: Login über Keycloak (Authorization Code Flow), die Session liegt in Valkey (`ciba:session`); verwaltet die Berechtigungen der User (In-Memory-Store, Valkey-Cache `permissions`), lädt sie einmal beim Login als Authorities und prüft sie für alle Endpunkte; liefert den User | `GET /api/me` |
| `config`     | gemeinsame Konfiguration: Caching mit Valkey; ein Cache-Fehler wird geloggt und als `ciba.cache.errors` gezählt, der Aufruf läuft ohne Cache weiter | – |

Valkey schreibt Cache-Einträge und Löschungen asynchron; ein Lesen direkt nach einer Änderung kann
kurz noch den alten Wert liefern. Jeder Eintrag läuft nach 10 Minuten ab
(`spring.cache.redis.time-to-live`), so bleibt ein veralteter Wert höchstens so lange stehen. Tests mit `@ApplicationModuleTest` laden das Modul `config` mit
`extraIncludes = ["config"]`.

Die Module sprechen nur über die Use-Case-Interfaces im jeweiligen Basis-Package miteinander;
`ModularityTest` prüft das. Die Regeln für alle Endpunkte stehen zentral in `SecurityConfig` des
Moduls `security`. Web-Tests anderer Module importieren `de.ciba.security.SecurityTestConfig`.

## Endpunkte

Alle Endpunkte außer `/actuator/health` und `/actuator/prometheus` brauchen einen Login über
Keycloak. Ohne Login leitet der Browser auf `/oauth2/authorization/keycloak` weiter; Aufrufe unter
`/api/` bekommen stattdessen 401. `POST /logout` beendet die Session und die Keycloak-Session.
Schreibende Aufrufe brauchen das CSRF-Token aus dem Cookie `XSRF-TOKEN` im Header `X-XSRF-TOKEN`.

| Endpunkt                            | Beschreibung                                            |
|-------------------------------------|---------------------------------------------------------|
| `GET /`                             | Startseite (`index.html`); das Frontend wird noch nicht gebaut |
| `GET /api/me`                       | eingeloggter User mit seinen Berechtigungen             |
| `GET /api/events?realm=<r>&days=<n>` | Events des Realms der letzten `n` Tage; braucht `events:read` |
| `/actuator/health`, `/actuator/info`, `/actuator/prometheus` | Actuator                  |

## Konfiguration

Quelle ist `src/main/resources/application.yml`; Port `8081`.

| Variable                  | Default                                  | Bedeutung                              |
|---------------------------|------------------------------------------|----------------------------------------|
| `VALKEY_HOST`             | `localhost`                              | Valkey (Cache)                         |
| `VALKEY_PORT`             | `6379`                                   | Valkey-Port                            |
| `DATABASE_URL`            | `jdbc:postgresql://localhost:5432/ciba`  | Postgres (Schema `ciba`)               |
| `DATABASE_USER`           | `ciba`                                   | Datenbank-User                         |
| `DATABASE_PASSWORD`       | `ciba`                                   | Datenbank-Passwort                     |
| `KEYCLOAK_URL`            | `http://localhost:8080`                  | Keycloak-URL für den Browser (Login, Logout); gegen sie wird der `iss`-Claim geprüft |
| `KEYCLOAK_BACKCHANNEL_URL`| `http://localhost:8080`                  | Keycloak-URL, unter der das Backend Token, Userinfo und Signaturschlüssel (JWKS) abruft |
| `KEYCLOAK_REALM`          | `ciba`                                   | Realm                                  |
| `KEYCLOAK_CLIENT_ID`     | `ciba`                                   | Client-ID                              |
| `KEYCLOAK_CLIENT_SECRET` | `ciba-local-secret`                      | Client-Secret (lokaler Wert aus dem Realm) |
| `NATS_URL`                | `nats://localhost:4222`                  | NATS                                   |
| `NATS_STREAM`             | `KEYCLOAK_EVENTS`                        | JetStream-Stream                       |
| `NATS_CONSUMER`           | `ciba`                                   | Name des Consumers                     |

## Starten

```bash
docker compose up -d --build   # komplett, Backend auf http://localhost:8081
```

Oder das Backend auf dem Host, die Infrastruktur aus docker-compose (Keycloak, Postgres, NATS, Valkey):

```bash
docker compose up -d postgres nats valkey keycloak
./gradlew bootRun
```

Bei `bootRun` erreicht das Backend Keycloak unter `http://localhost:8080`, beide Variablen bleiben auf dem Default.

In docker-compose sind die URLs getrennt: der Browser meldet sich über `KEYCLOAK_URL=http://localhost:8080`
an, Token, Userinfo und Schlüssel holt das Backend intern über `KEYCLOAK_BACKCHANNEL_URL=http://keycloak:8080`.
Deshalb registriert `KeycloakClientConfig` den Client ohne OIDC-Discovery.

Prometheus in docker-compose scrapt nur den Compose-Service `ciba:8081`, nicht eine
`bootRun`-Instanz auf dem Host.

## Build und Test

```bash
./gradlew build                                              # Build und alle Tests
./gradlew test --tests 'de.ciba.ModularityTest'      # ein Test
```

Tests mit Postgres, NATS oder Valkey brauchen Docker (Testcontainers).

## Datenbank und Modulith-Doku

Liquibase-Changelog: `src/main/resources/db/changelog/` (neue Changesets anhängen, bestehende nicht ändern).
Liegen Tabelle `ciba.user_event` oder Index `user_event_realm_name_time` schon vor, markiert
Liquibase die Changesets 001 und 002 nur als ausgeführt (Preconditions mit `MARK_RAN`).
Der Build erzeugt die Modulith-Dokumentation in `build/spring-modulith-docs`.
