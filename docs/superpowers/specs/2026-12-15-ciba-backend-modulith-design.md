# ciba-backend: Spring Modulith statt Dashboard, Event- und Permission-Service

## Ziel
Ein einziges deployables Spring-Boot-Projekt `ciba-backend` (Gradle, Kotlin) ersetzt das
Dashboard-Backend, `ciba-event-service` und `ciba-user-permission-service`. Spring Modulith wird
konsequent genutzt: verifizierte Modulgrenzen, Modultests.

## Entscheidungen
- Nach außen nur REST. gRPC und `ciba-protobuf` entfallen; `SetPermissions` ist nur intern.
- `ciba-dashboard` wird gelöscht bis auf `ciba-dashboard/frontend`, das unverändert liegen bleibt und
  nicht eingebunden wird. `ciba-event-service`, `ciba-user-permission-service` und `ciba-protobuf`
  werden gelöscht.
- Berechtigungen bleiben im Speicher (Standardrechte `events:read`, `events:write`, `users:read`)
  mit Valkey-Cache davor.
- `GET /api/events` steht hinter dem Login.

## Build
- Versionen aus `ciba-dashboard/gradle/libs.versions.toml` übernehmen (Kotlin 2.4.21, Spring Boot
  4.2.0, Gradle 9.7.0, JVM 25, kotlin-logging, mockk, Kotest; Mockito ausgeschlossen).
- Neu: Spring Modulith (BOM, zu Boot 4.2 passend), `io.nats:jnats`, Liquibase (Postgres),
  `spring-boot-starter-jdbc`, `spring-boot-starter-cache`, `spring-boot-starter-data-redis`,
  Testcontainers (Postgres, Valkey, NATS).
- Entfällt: grpc, Resilience4j, node-gradle.
- `./gradlew build` baut und testet alles.

## Module (Paket `de.ciba.backend`)
Jedes Modul intern hexagonal (`adapter/inbound`, `adapter/outbound`, `application`, `domain`)
wie im bisherigen Dashboard. Öffentliche API eines Moduls: nur seine Use-Case-Interfaces und
Domain-Typen im Modul-Wurzelpaket bzw. per `@NamedInterface`.

### `permission`
- API: `GetPermissionsUseCase.getPermissions(userId): Permissions`,
  `SetPermissionsUseCase.setPermissions(userId, permissions): Permissions`.
- Leere `userId` → `PermissionLookupException` (Teil der Modul-API).
- Store: `InMemoryPermissionStore` (ConcurrentHashMap), Standardrechte für unbekannte User.
- Cache: Spring Cache `permissions` auf Valkey (`@Cacheable` beim Lesen, `@CachePut` beim
  Schreiben). Cache-Fehler brechen den Aufruf nicht ab (`CacheErrorHandler` loggt und zählt;
  Metrik `ciba_permission_cache_requests_total{result=hit|miss|error}` entfällt zugunsten der
  Spring-Cache-Metriken, `error` über den Error-Handler).

### `event`
- NATS-Consumer mit jnats: Stream `KEYCLOAK_EVENTS`, durable Consumer `ciba-backend`, Filter
  `keycloak.event.user.>`, AckExplicit, DeliverAll. Wiederholt alle 5 s, bis der Stream existiert.
  Unlesbares JSON → `term()`, Speicherfehler → `nakWithDelay(5s)`, Speicher-Timeout 5 s.
- Persistenz: Liquibase im Schema `events`, Master-Changelog
  `db/changelog/db.changelog-master.yaml` mit den SQL-Changesets `001-create-user-event.sql` und
  `002-index-user-event-realm-name-time.sql` (Inhalt wie golang-migrate, mit Rollback). `JdbcClient`, Insert mit
  `ON CONFLICT (id) DO NOTHING` wie bisher.
- REST: `GET /api/events?realm=<pflicht>&days=<1..90, default 7>`, neueste zuerst, max. 1000.
  Ungültige Parameter → 400.

### `dashboard`
- `SecurityConfig` wie bisher (oauth2Login gegen Keycloak, `csrf.spa()`, 401 für `/api/**`,
  OIDC-Logout, Actuator health/prometheus offen).
- `PermissionOidcUserService` ruft `GetPermissionsUseCase` direkt auf; Fehler → Login schlägt mit
  `permission_lookup_failed` fehl.
- `GET /api/me`, `GET /` → `/index.html`.
- Sessions in Valkey (Namespace `ciba-backend:session`).

Abhängigkeiten: `dashboard → permission`; `event` unabhängig.

## Konfiguration (`application.yml`)
- Port 8081.
- Env: `KEYCLOAK_PUBLIC_URL`, `KEYCLOAK_INTERNAL_URL`, `KEYCLOAK_REALM`, `KEYCLOAK_CLIENT_ID`, `KEYCLOAK_CLIENT_SECRET`, `VALKEY_HOST`,
  `VALKEY_PORT`, `DATABASE_URL`/`DATABASE_USER`/`DATABASE_PASSWORD` (Default
  `jdbc:postgresql://localhost:5432/ciba`, `events`/`events`, Schema `events`), `NATS_URL`,
  `NATS_STREAM`, `NATS_CONSUMER`.
- Eigene Properties als `@ConfigurationProperties` (`ciba.events.*`).
- Der NATS-Consumer lässt sich per `ciba.events.consumer.enabled` abschalten (für Tests).

## Tests
- `ModularityTest`: `ApplicationModules.of(...).verify()` und Dokumentation (`Documenter`).
- Unit-Tests (JUnit 5, mockk, Kotest) portiert aus Dashboard und Go-Tests: Services, Controller
  (`@WebMvcTest`), OIDC-User-Service, Cache-Error-Handler, Event-JSON-Mapping,
  Consumer-Ack-Verhalten.
- Integration: `@ApplicationModuleTest` für `event` mit Testcontainers Postgres (Store) und
  `permission` mit Testcontainers Valkey. Ohne Docker werden diese übersprungen.

## Infrastruktur und Doku
- `docker-compose.yaml`: Services `ciba-event-service` und `ciba-user-permission-service`
  entfernen, Service `ciba-backend` (Port 8081, `Dockerfile` in `ciba-backend`, mehrstufig mit
  Gradle-Build) hinzufügen. `./gradlew bootRun` auf dem Host funktioniert weiterhin.
- Keycloak in Compose bekommt `KC_HOSTNAME=http://localhost:8080` und
  `KC_HOSTNAME_BACKCHANNEL_DYNAMIC=true`, damit `iss` immer `http://localhost:8080/realms/ciba` ist.
- Der OIDC-Provider wird ohne `issuer-uri` (keine Discovery beim Start) explizit konfiguriert:
  `KEYCLOAK_PUBLIC_URL` (Browser: authorization, end_session) und `KEYCLOAK_INTERNAL_URL`
  (Backchannel: token, jwks, userinfo), beide Default `http://localhost:8080`, plus
  `KEYCLOAK_REALM` (`ciba`). Die `ClientRegistration` wird im Code gebaut (`KeycloakProperties`),
  mit `issuerUri` `<public>/realms/<realm>` (Spring prüft damit `iss`, ohne Discovery) und
  `end_session_endpoint` in den Provider-Metadaten, damit der OIDC-Logout funktioniert.
- `prometheus.yml`: Ziele der Go-Services entfernen, Backend über `ciba-backend:8081`.
- `README.md`, `AGENTS.md` (VERIFY_CMDS, Protected Zones, Skills) und neue
  `ciba-backend/README.md` anpassen. Protected Zone neu: `ciba-backend/src/main/resources/db/changelog/`.
- Keycloak-Client `ciba-dashboard` bleibt unverändert (Redirect-URI auf 8081).
