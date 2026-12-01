# ciba-keycloak

Keycloak image with custom SPIs for CIBA. Gradle multi-project: the root holds the
`Dockerfile`, every subproject is one Keycloak SPI (provider JAR).

## Modules

| Module        | SPI                            | Provider ID                   |
|---------------|--------------------------------|-------------------------------|
| `example-spi` | `EventListenerProviderFactory` | `ciba-example-event-listener` |

## Build

```bash
./gradlew build                  # compile and test all SPIs
docker build -t ciba-keycloak .  # build the provider JARs and the Keycloak image
docker run --rm -p 8080:8080 \
  -e KC_BOOTSTRAP_ADMIN_USERNAME=admin -e KC_BOOTSTRAP_ADMIN_PASSWORD=admin \
  ciba-keycloak start-dev
```

## Adding an SPI

1. Create a subproject, `include` it in `settings.gradle.kts` and apply the convention plugin
   `plugins { id("keycloak-spi") }` (defined in `buildSrc/src/main/kotlin/keycloak-spi.gradle.kts`).
2. Depend on Keycloak via `compileOnly(libs.bundles.keycloak)`, implement the provider factory and register it in
   `src/main/resources/META-INF/services/<factory interface FQN>`.

The Dockerfile copies every `*/build/libs/*.jar` into `/opt/keycloak/providers`, so new
modules need no Dockerfile change.
