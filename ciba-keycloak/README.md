# ciba-keycloak

Keycloak image with custom SPIs for CIBA. Gradle multi-project: the root holds the
`Dockerfile`, every subproject is one Keycloak SPI (provider JAR).

## Modules

| Module               | SPI                    | Provider ID          |
|----------------------|------------------------|----------------------|
| `ciba-event-listener` | `EventListenerProviderFactory` | `ciba-nats` |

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
| Client `ciba`            | confidential, secret `ciba-local-secret`, standard flow, redirect and post-logout URIs `http://localhost:*` |
| `max.mustermann`         | password `123456`                                                            |
| Languages                | German (default) and English                                                 |
| Event listeners          | `jboss-logging`, `ciba-nats`                                                 |

Try the login in the account console: http://localhost:8080/realms/ciba/account

## Keycloak configuration

The realm is managed with [OpenTofu](https://opentofu.org) and [Terragrunt](https://terragrunt.gruntwork.io)
(provider `keycloak/keycloak`). Install both locally, e.g. `brew install opentofu terragrunt`.

| Path                              | Content                                                                   |
|-----------------------------------|---------------------------------------------------------------------------|
| `terraform/modules/ciba-realm/`   | realm, event listeners, users, client |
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
