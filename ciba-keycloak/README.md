# ciba-keycloak

Keycloak image with custom SPIs for CIBA. Gradle multi-project: the root holds the
`Dockerfile`, every subproject is one Keycloak SPI (provider JAR).

## Modules

| Module               | SPI                    | Provider ID          |
|----------------------|------------------------|----------------------|
| `ciba-authenticator` | `AuthenticatorFactory` | `ciba-authenticator` |
| `ciba-authenticator` | `RealmResourceProviderFactory` | `ciba`        |
| `ciba-authenticator` | `ProtocolMapper`       | `ciba-actor-mapper`  |
| `ciba-event-listener` | `EventListenerProviderFactory` | `ciba-nats` |

### ciba-authenticator

Lets an agent log in only as a customer, never as themselves. Agents are members of the
configured group (or one of its subgroups); every other user passes the step unchanged, and so
does everyone while no group is configured.

1. After the agent's username/password, the step shows a form for the customer's username
   (`ciba-authenticator.ftl`).
2. It creates a CIBA request (the state) for the customer, stores its ID in the authentication
   session and shows a waiting page (`ciba-waiting.ftl`) that re-checks the request every 2 seconds.
3. The customer approves or denies the request through the REST API below.
4. Approved: the flow continues as the customer (`clearUser`, `setUser`). Denied or expired: the
   flow ends with an error page; the agent stays logged out.
5. The agent's user ID and username stay in the user session notes `ciba.agent.id` and
   `ciba.agent.username`. The protocol mapper **CIBA Actor** (`ciba-actor-mapper`) turns them into
   the actor claim of RFC 8693 in ID, access and userinfo tokens:
   `"act": {"sub": "<agent user id>", "preferred_username": "<agent username>"}`.
   Sessions without an agent get no `act` claim.

The pages and texts are theme resources of the provider JAR (`src/main/resources/theme-resources/`),
which Keycloak adds to every theme:

| Folder       | Content                                                   | Used as                       |
|--------------|-----------------------------------------------------------|-------------------------------|
| `templates/` | `ciba-authenticator.ftl`, `ciba-waiting.ftl`              | `form().createForm(…)`        |
| `resources/` | `js/ciba-waiting.js` (re-submits the waiting page)        | `${url.resourcesPath}/js/…`   |
| `messages/`  | `messages_de.properties`, `messages_en.properties`        | `${msg("…")}`, `setError("…")` |

Requests live in Keycloak's single-use object store (Infinispan) behind the interface
`CibaRequestStore`; they are lost when Keycloak restarts. A customer has at most one pending
request, a new one replaces it.

| Setting                      | Key             | Default |
|------------------------------|-----------------|---------|
| Group of the agents          | `ciba.group`    | none    |
| Request lifespan (seconds)   | `ciba.lifespan` | `300`   |

REST API for the customer, under `/realms/{realm}/ciba`, authenticated with the customer's
access token (`Authorization: Bearer …`):

| Method and path                  | Result                                                       |
|----------------------------------|--------------------------------------------------------------|
| `GET /requests`                  | `200` with the pending request of the caller (list, 0 or 1)  |
| `POST /requests/{id}/approve`    | `204`; `404` if unknown, expired, decided or not the caller's |
| `POST /requests/{id}/deny`       | as approve                                                   |

Without a valid token every call returns `401`.

Set up in the admin console:

1. Copy the `browser` flow and add the step **CIBA Authenticator** after the username/password
   form, with requirement **Required**.
2. Open the step's settings and select the group (stored as path, e.g. `/ciba`).
3. Bind the copied flow as browser flow.

### ciba-event-listener

Publishes every user event of a realm to a [NATS JetStream](https://docs.nats.io/nats-concepts/jetstream)
stream. Consumers decide which event types they process. Admin events are not published yet.

- Subject: `<prefix>.user.<TYPE>`, e.g. `keycloak.event.user.LOGIN`; the realm is in the payload.
- Payload: JSON with `id`, `time`, `type`, `realmId`, `realmName`, `clientId`, `userId`,
  `sessionId`, `ipAddress`, `error`, `details`; fields without a value are left out.
- Header `Nats-Msg-Id` is the event ID, so JetStream drops duplicates.
- An event is published only after the Keycloak transaction has committed, without waiting for
  JetStream's acknowledgement.
- On startup, and on every reconnect, the factory creates the stream (file storage, subjects
  `<prefix>.>`) if it does not exist. An existing stream with a different configuration is kept.
- Meant for audit and monitoring: NATS being down never fails or slows a login. Keycloak starts
  without NATS, the client keeps reconnecting and buffers messages meanwhile. Messages that cannot
  be published are logged as warning (`Event not published`, `Event publishing failed`) and may
  be lost; after a timeout or a closed connection they may still have been stored. Published
  events are logged on debug level (`Event published`).

| Setting          | Option (env)                                       | Default                 |
|------------------|----------------------------------------------------|-------------------------|
| NATS server      | `KC_SPI_EVENTS_LISTENER__CIBA_NATS__URL`            | `nats://localhost:4222` |
| Stream           | `KC_SPI_EVENTS_LISTENER__CIBA_NATS__STREAM`         | `KEYCLOAK_EVENTS`       |
| Subject prefix   | `KC_SPI_EVENTS_LISTENER__CIBA_NATS__SUBJECT_PREFIX` | `keycloak.event`        |

Enable it per realm under *Realm settings → Events → Event listeners* (`ciba-nats`); the
OpenTofu module does this for the realm `ciba`.

## Build

```bash
./gradlew build                  # compile and test all SPIs, collect the provider JARs in build/providers/
docker build -t ciba-keycloak .  # Keycloak image with the JARs from build/providers/
```

Gradle builds the JARs before Docker; the `Dockerfile` only copies `build/providers/` and runs
`kc.sh build`. Run `./gradlew build` first, otherwise the image has no or outdated providers.

The SPI JARs contain only their own classes. The task `providerJars` (part of `assemble`) resolves
the runtime dependencies of all SPIs together and puts each library once into `build/providers/`,
so two SPIs never ship the same classes (Quarkus warns about split packages otherwise). Libraries
Keycloak ships itself are left out: BouncyCastle and JSpecify.

## Run locally

`docker-compose.yaml` lies in the root of the monorepo. From there:

```bash
(cd ciba-keycloak && ./gradlew build)  # provider JARs for the image
docker compose up --build              # Keycloak on http://localhost:8080 (admin/admin), Postgres and NATS in the background
docker compose down -v                 # stop and delete the database and NATS volumes
```

NATS with JetStream listens on `localhost:4222`, its monitoring on http://localhost:8222. Watch the
events with the NATS CLI of the `nats-box` service (profile `tools`, also from the monorepo root):

```bash
docker compose run --rm nats-box nats sub 'keycloak.event.>'                  # live
docker compose run --rm -T nats-box nats stream get KEYCLOAK_EVENTS 1         # stored message 1
```

Then apply the Keycloak configuration from your machine with OpenTofu and Terragrunt (see
[Keycloak configuration](#keycloak-configuration)). The realm `ciba` contains:

| What                     | Details                                                                      |
|--------------------------|------------------------------------------------------------------------------|
| Client `ciba`            | confidential, secret `ciba-local-secret`, standard flow, redirect and post-logout URIs `http://localhost:*`, mapper **CIBA Actor** |
| Group `Agent`            | agents: log in only as a customer                                            |
| `max.mustermann.agent`   | password `123456`, member of `Agent` → enters a customer's username          |
| `max.mustermann`         | password `123456`, no group → normal login, approves requests through the REST API |
| Languages                | German (default) and English                                                 |
| Browser flow             | `ciba-browser`: cookie or username/password, then CIBA Authenticator (`/Agent`) |
| Event listeners          | `jboss-logging`, `ciba-nats`                                                 |

Try the login in the account console: http://localhost:8080/realms/ciba/account. Log in as
`max.mustermann.agent` and enter `max.mustermann`; the customer then approves or denies the request
through the REST API (see [ciba-authenticator](#ciba-authenticator)) with their access token. A
frontend for this is planned in `ciba-dashboard`.

## Keycloak configuration

The realm is managed with [OpenTofu](https://opentofu.org) and [Terragrunt](https://terragrunt.gruntwork.io)
(provider `keycloak/keycloak`). Install both locally, e.g. `brew install opentofu terragrunt`.

| Path                              | Content                                                                   |
|-----------------------------------|---------------------------------------------------------------------------|
| `terraform/modules/ciba-realm/`   | realm, event listeners, group, users, client with mapper, flows, authenticator config, bindings |
| `terraform/environments/root.hcl` | uses `tofu`, provider login, local backend                                |
| `terraform/environments/local/`   | inputs of the local environment: client secret, redirect URIs, test users |

Apply it once Keycloak runs (`docker compose up` in the monorepo root):

```bash
cd terraform/environments/local
terragrunt init
terragrunt plan
terragrunt apply
```

| Environment variable | Default                 | Meaning                         |
|----------------------|-------------------------|---------------------------------|
| `KEYCLOAK_URL`       | `http://localhost:8080` | Keycloak to configure           |
| `KEYCLOAK_USER`      | `admin`                 | admin user of the realm master  |
| `KEYCLOAK_PASSWORD`  | `admin`                 | its password                    |
| `CIBA_STATE_DIR`     | `terraform/environments/.state` | where the local state is kept (gitignored) |

The state belongs to the database: after `docker compose down -v`, delete
`terraform/environments/.state` too, then apply again.

## Adding an SPI

1. Create a subproject, `include` it in `settings.gradle.kts` and apply the convention plugin
   `plugins { id("keycloak-spi") }` (defined in `buildSrc/src/main/kotlin/keycloak-spi.gradle.kts`).
2. Depend on Keycloak via `compileOnly(libs.bundles.keycloak)`, implement the provider factory and register it in
   `src/main/resources/META-INF/services/<factory interface FQN>`.

The Dockerfile copies every `*/build/libs/*.jar` into `/opt/keycloak/providers`, so new
modules need no Dockerfile change.
