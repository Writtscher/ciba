# ciba-keycloak

Keycloak image with custom SPIs for CIBA. Gradle multi-project: the root holds the
`Dockerfile`, every subproject is one Keycloak SPI (provider JAR).

## Modules

| Module               | SPI                    | Provider ID          |
|----------------------|------------------------|----------------------|
| `ciba-authenticator` | `AuthenticatorFactory` | `ciba-authenticator` |

### ciba-authenticator

Authentication step that shows the CIBA page (`ciba-authenticator.ftl`, currently empty) to
users who are members of the configured group or one of its subgroups. All other users pass
the step unchanged, and so does everyone while no group is configured.

Set up in the admin console:

1. Copy the `browser` flow and add the step **CIBA Authenticator** after the username/password
   form, with requirement **Required**.
2. Open the step's settings and select the group (stored as path, e.g. `/ciba`).
3. Bind the copied flow as browser flow.

## Build

```bash
./gradlew build                  # compile and test all SPIs
docker build -t ciba-keycloak .  # build the provider JARs and the Keycloak image
```

## Run locally

```bash
docker compose up --build        # Keycloak on http://localhost:8080 (admin/admin), Postgres in the background
docker compose down -v           # stop and delete the database volume
```

After Keycloak is up, `keycloak-config-cli` imports `config/*.yaml` once and exits. The realm
`ciba` contains:

| What                     | Details                                                                      |
|--------------------------|------------------------------------------------------------------------------|
| Client `ciba`            | confidential, secret `ciba-local-secret`, standard flow, redirect URIs `http://localhost:*` |
| Group `Agent`            | gets the CIBA page after login                                               |
| `max.mustermann.agent`   | password `123456`, member of `Agent` → sees the CIBA page                    |
| `max.mustermann`         | password `123456`, no group → normal login                                   |
| Browser flow             | `ciba-browser`: cookie or username/password, then CIBA Authenticator (`/Agent`) |

Try it in the account console: http://localhost:8080/realms/ciba/account

## Adding an SPI

1. Create a subproject, `include` it in `settings.gradle.kts` and apply the convention plugin
   `plugins { id("keycloak-spi") }` (defined in `buildSrc/src/main/kotlin/keycloak-spi.gradle.kts`).
2. Depend on Keycloak via `compileOnly(libs.bundles.keycloak)`, implement the provider factory and register it in
   `src/main/resources/META-INF/services/<factory interface FQN>`.

The Dockerfile copies every `*/build/libs/*.jar` into `/opt/keycloak/providers`, so new
modules need no Dockerfile change.
