# ciba-backend Modulith Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Replace the dashboard backend, `ciba-event-service` and `ciba-user-permission-service` with one Spring Modulith app `ciba-backend`.

**Architecture:** One Gradle Kotlin Spring Boot app with three Spring Modulith modules under `de.ciba.backend`: `permission`, `event`, `dashboard`. Each module is hexagonal inside; only the module root package is its public API. `dashboard → permission`, `event` stands alone.

**Tech Stack:** Kotlin 2.4.21, Spring Boot 4.2.0, Spring Modulith 2.2.0, Gradle 9.7.0, JVM 25, jnats 2.27.0, Liquibase, Spring JDBC (`JdbcClient`), Spring Cache + Spring Data Redis (Valkey), Spring Session Redis, Jackson 3, JUnit 5, mockk, Kotest, Testcontainers.

**Spec:** `docs/superpowers/specs/2026-12-15-ciba-backend-modulith-design.md`

## Global Constraints
- Versions as in `ciba-dashboard/gradle/libs.versions.toml`: Kotlin 2.4.21, Spring Boot 4.2.0, kotlin-logging 8.0.7, mockk 1.14.13, Kotest 6.2.7; Gradle wrapper 9.7.0; JVM target 25. Mockito excluded from tests.
- New: `org.springframework.modulith:spring-modulith-bom:2.2.0`, `io.nats:jnats:2.27.0`. Testcontainers/Liquibase/Jackson versions come from the Spring Boot BOM.
- No gRPC, no Resilience4j, no node-gradle, no `ciba-protobuf`.
- Port 8081. Base package `de.ciba.backend`. Main class `de.ciba.backend.Bootstrap`.
- Load skill `kotlin-conventions` (and `dias-kotlin-conventions`, `dias-mockk-kotest-testing`, `dias-spring-boot-kotlin-conventions`) before writing Kotlin. Tests use `// given`, `// when`, `// then` like the existing dashboard tests.
- Testcontainers tests are annotated `@Testcontainers(disabledWithoutDocker = true)`.
- Every commit: Conventional Commits, scope `backend`; never on `main` (branch `feat/modulith`).
- Verify in `ciba-backend`: `./gradlew build`.

## Review Focus
- A Keycloak event JSON with unknown fields, missing optional fields or `time` missing → stored, not terminated (Task 5 test `unknown and missing fields are accepted`).
- Valkey down at login → permissions still come from the store, login works (Task 2 test `PermissionCacheUnavailableTest`).
- `GET /api/events` with `days=0`, `days=91`, `days=abc`, blank `realm` → 400, not 500 (Task 4 tests).
- Redelivered event (same `id`) → stored once, no error (Task 3 test `save ignores a duplicate id`).
- NATS stream missing at start → app starts, consumer retries (Task 5 test `start retries until the stream exists` on the setup function).

---

### Task 1: Scaffold `ciba-backend`

**Files:**
- Create: `ciba-backend/settings.gradle.kts`, `ciba-backend/build.gradle.kts`, `ciba-backend/gradle/libs.versions.toml`
- Copy: `ciba-dashboard/gradlew`, `gradlew.bat`, `gradle/wrapper/*` → `ciba-backend/`
- Create: `ciba-backend/.gitignore`, `ciba-backend/.dockerignore`, `ciba-backend/Dockerfile`
- Create: `ciba-backend/src/main/kotlin/de/ciba/backend/Bootstrap.kt`
- Create: `ciba-backend/src/main/resources/application.yml`
- Test: `ciba-backend/src/test/kotlin/de/ciba/backend/ModularityTest.kt`

**Interfaces:**
- Produces: the Gradle catalog aliases used by later tasks (see file), `Bootstrap`.

- [ ] **Step 1: Copy the wrapper**

```bash
cd ciba-backend
cp ../ciba-dashboard/gradlew ../ciba-dashboard/gradlew.bat .
mkdir -p gradle/wrapper && cp ../ciba-dashboard/gradle/wrapper/* gradle/wrapper/
```

- [ ] **Step 2: Write `settings.gradle.kts`**

```kotlin
rootProject.name = "ciba-backend"
```

- [ ] **Step 3: Write `gradle/libs.versions.toml`**

```toml
[versions]
kotlin = "2.4.21"
spring-boot = "4.2.0"
spring-modulith = "2.2.0"
jnats = "2.27.0"
kotlin-logging = "8.0.7"
mockk = "1.14.13"
kotest = "6.2.7"

[libraries]
spring-modulith-bom = { module = "org.springframework.modulith:spring-modulith-bom", version.ref = "spring-modulith" }
spring-modulith-starter-core = { module = "org.springframework.modulith:spring-modulith-starter-core" }
spring-modulith-starter-test = { module = "org.springframework.modulith:spring-modulith-starter-test" }
spring-boot-starter-webmvc = { module = "org.springframework.boot:spring-boot-starter-webmvc" }
spring-boot-starter-security-oauth2-client = { module = "org.springframework.boot:spring-boot-starter-security-oauth2-client" }
spring-boot-starter-session-data-redis = { module = "org.springframework.boot:spring-boot-starter-session-data-redis" }
spring-boot-starter-data-redis = { module = "org.springframework.boot:spring-boot-starter-data-redis" }
spring-boot-starter-cache = { module = "org.springframework.boot:spring-boot-starter-cache" }
spring-boot-starter-jdbc = { module = "org.springframework.boot:spring-boot-starter-jdbc" }
spring-boot-starter-liquibase = { module = "org.springframework.boot:spring-boot-starter-liquibase" }
spring-boot-starter-actuator = { module = "org.springframework.boot:spring-boot-starter-actuator" }
spring-boot-starter-webmvc-test = { module = "org.springframework.boot:spring-boot-starter-webmvc-test" }
spring-boot-starter-security-oauth2-client-test = { module = "org.springframework.boot:spring-boot-starter-security-oauth2-client-test" }
spring-boot-testcontainers = { module = "org.springframework.boot:spring-boot-testcontainers" }
testcontainers-junit-jupiter = { module = "org.testcontainers:testcontainers-junit-jupiter" }
testcontainers-postgresql = { module = "org.testcontainers:testcontainers-postgresql" }
postgresql = { module = "org.postgresql:postgresql" }
jackson-module-kotlin = { module = "tools.jackson.module:jackson-module-kotlin" }
micrometer-registry-prometheus = { module = "io.micrometer:micrometer-registry-prometheus" }
jnats = { module = "io.nats:jnats", version.ref = "jnats" }
kotlin-logging = { module = "io.github.oshai:kotlin-logging-jvm", version.ref = "kotlin-logging" }
kotlin-reflect = { module = "org.jetbrains.kotlin:kotlin-reflect" }
mockk = { module = "io.mockk:mockk", version.ref = "mockk" }
kotest-assertions-core = { module = "io.kotest:kotest-assertions-core", version.ref = "kotest" }
junit-platform-launcher = { module = "org.junit.platform:junit-platform-launcher" }

[plugins]
kotlin-jvm = { id = "org.jetbrains.kotlin.jvm", version.ref = "kotlin" }
kotlin-spring = { id = "org.jetbrains.kotlin.plugin.spring", version.ref = "kotlin" }
spring-boot = { id = "org.springframework.boot", version.ref = "spring-boot" }
```

- [ ] **Step 4: Write `build.gradle.kts`**

```kotlin
import org.jetbrains.kotlin.gradle.dsl.JvmTarget

plugins {
    alias(libs.plugins.kotlin.jvm)
    alias(libs.plugins.kotlin.spring)
    alias(libs.plugins.spring.boot)
}

repositories {
    mavenCentral()
}

dependencies {
    implementation(platform(org.springframework.boot.gradle.plugin.SpringBootPlugin.BOM_COORDINATES))
    implementation(platform(libs.spring.modulith.bom))
    implementation(libs.spring.modulith.starter.core)
    implementation(libs.spring.boot.starter.webmvc)
    implementation(libs.spring.boot.starter.security.oauth2.client)
    implementation(libs.spring.boot.starter.session.data.redis)
    implementation(libs.spring.boot.starter.data.redis)
    implementation(libs.spring.boot.starter.cache)
    implementation(libs.spring.boot.starter.jdbc)
    implementation(libs.spring.boot.starter.liquibase)
    implementation(libs.spring.boot.starter.actuator)
    implementation(libs.jackson.module.kotlin)
    implementation(libs.jnats)
    implementation(libs.kotlin.reflect)
    implementation(libs.kotlin.logging)

    runtimeOnly(libs.postgresql)
    runtimeOnly(libs.micrometer.registry.prometheus)

    testImplementation(platform(org.springframework.boot.gradle.plugin.SpringBootPlugin.BOM_COORDINATES))
    testImplementation(platform(libs.spring.modulith.bom))
    testImplementation(libs.spring.modulith.starter.test)
    testImplementation(libs.spring.boot.starter.webmvc.test)
    testImplementation(libs.spring.boot.starter.security.oauth2.client.test)
    testImplementation(libs.spring.boot.testcontainers)
    testImplementation(libs.testcontainers.junit.jupiter)
    testImplementation(libs.testcontainers.postgresql)
    testImplementation(libs.mockk)
    testImplementation(libs.kotest.assertions.core)
    testRuntimeOnly(libs.junit.platform.launcher)
}

kotlin {
    compilerOptions {
        jvmTarget.set(JvmTarget.JVM_25)
        freeCompilerArgs.add("-Xjsr305=strict")
    }
}

tasks.withType<JavaCompile>().configureEach {
    options.release.set(25)
}

configurations.testImplementation {
    // mockk replaces Mockito, which spring-boot-starter-test brings
    exclude(group = "org.mockito")
}

tasks.withType<Test>().configureEach {
    useJUnitPlatform()
}
```

- [ ] **Step 5: Write `Bootstrap.kt`**

```kotlin
package de.ciba.backend

import org.springframework.boot.autoconfigure.SpringBootApplication
import org.springframework.boot.runApplication

@SpringBootApplication
class Bootstrap

fun main(args: Array<String>) {
    runApplication<Bootstrap>(*args)
}
```

- [ ] **Step 6: Write `application.yml` (complete; later tasks only read from it)**

```yaml
server:
  port: 8081

spring:
  application:
    name: ciba-backend
  data:
    redis:
      host: ${VALKEY_HOST:localhost}
      port: ${VALKEY_PORT:6379}
      timeout: 200ms
  datasource:
    url: ${DATABASE_URL:jdbc:postgresql://localhost:5432/ciba}
    username: ${DATABASE_USER:events}
    password: ${DATABASE_PASSWORD:events}
    hikari:
      schema: events
  jdbc:
    template:
      query-timeout: 5s
  liquibase:
    change-log: classpath:db/changelog/db.changelog-master.yaml
    default-schema: events
  cache:
    type: redis
    cache-names: permissions
  session:
    redis:
      namespace: ciba-backend:session

ciba:
  keycloak:
    public-url: ${KEYCLOAK_PUBLIC_URL:http://localhost:8080}
    internal-url: ${KEYCLOAK_INTERNAL_URL:http://localhost:8080}
    realm: ${KEYCLOAK_REALM:ciba}
    client-id: ${KEYCLOAK_CLIENT_ID:ciba-dashboard}
    client-secret: ${KEYCLOAK_CLIENT_SECRET:ciba-local-secret}
  events:
    consumer:
      enabled: true
      url: ${NATS_URL:nats://localhost:4222}
      stream: ${NATS_STREAM:KEYCLOAK_EVENTS}
      name: ${NATS_CONSUMER:ciba-backend}

management:
  endpoints:
    web:
      exposure:
        include: health,info,prometheus
```

- [ ] **Step 7: Write the failing modularity test**

```kotlin
package de.ciba.backend

import org.junit.jupiter.api.Test
import org.springframework.modulith.core.ApplicationModules
import org.springframework.modulith.docs.Documenter

class ModularityTest {
    private val modules = ApplicationModules.of(Bootstrap::class.java)

    @Test
    fun `modules keep their boundaries`() {
        // when / then
        modules.verify()
    }

    @Test
    fun `module documentation is written`() {
        // when / then
        Documenter(modules).writeDocumentation()
    }
}
```

- [ ] **Step 8: `.gitignore`, `.dockerignore`, `Dockerfile`**

`.gitignore` and `.dockerignore`:
```
build/
.gradle/
.kotlin/
.idea/
*.iml
```

`Dockerfile`:
```dockerfile
# syntax=docker/dockerfile:1
FROM eclipse-temurin:25-jdk AS build
WORKDIR /src
COPY . .
# bootJar builds the executable JAR without running the tests.
RUN ./gradlew bootJar --no-daemon

FROM eclipse-temurin:25-jre
COPY --from=build /src/build/libs/ciba-backend.jar /app/ciba-backend.jar
EXPOSE 8081
ENTRYPOINT ["java", "-jar", "/app/ciba-backend.jar"]
```
Also add to `build.gradle.kts`: `tasks.bootJar { archiveFileName.set("ciba-backend.jar") }`.

- [ ] **Step 9: Run** `./gradlew test --tests 'de.ciba.backend.ModularityTest'` → PASS (no modules yet).

- [ ] **Step 10: Commit** `feat(backend): scaffold the ciba-backend modulith`

---

### Task 2: Module `permission`

**Files** (all under `ciba-backend/src/main/kotlin/de/ciba/backend/permission/`):
- Create: `Permissions.kt`, `PermissionLookupException.kt`, `GetPermissionsUseCase.kt`, `SetPermissionsUseCase.kt` (module API, root package)
- Create: `application/PermissionService.kt`, `application/port/outbound/PermissionStore.kt`
- Create: `adapter/outbound/memory/InMemoryPermissionStore.kt`
- Create: `config/PermissionCacheConfig.kt`, `config/PermissionCacheErrorHandler.kt`
- Test: `src/test/kotlin/de/ciba/backend/permission/application/PermissionServiceTest.kt`, `.../adapter/outbound/memory/InMemoryPermissionStoreTest.kt`, `.../config/PermissionCacheErrorHandlerTest.kt`, `.../PermissionCacheUnavailableTest.kt`

**Interfaces:**
- Produces:
  - `data class Permissions(val permissions: List<String>, val userId: String) : java.io.Serializable`
  - `class PermissionLookupException(message: String, cause: Throwable? = null) : RuntimeException`
  - `interface GetPermissionsUseCase { fun getPermissions(userId: String): Permissions }`
  - `interface SetPermissionsUseCase { fun setPermissions(userId: String, permissions: List<String>): Permissions }`

- [ ] **Step 1: Failing tests**

`InMemoryPermissionStoreTest`:
```kotlin
package de.ciba.backend.permission.adapter.outbound.memory

import io.kotest.matchers.collections.shouldContainExactly
import org.junit.jupiter.api.Test

class InMemoryPermissionStoreTest {
    private val store = InMemoryPermissionStore()

    @Test
    fun `findPermissions returns the defaults for an unknown user`() {
        // when
        val permissions = store.findPermissions("alice")

        // then
        permissions shouldContainExactly listOf("events:read", "events:write", "users:read")
    }

    @Test
    fun `findPermissions returns what was set`() {
        // given
        store.savePermissions("alice", listOf("users:write"))

        // when
        val permissions = store.findPermissions("alice")

        // then
        permissions shouldContainExactly listOf("users:write")
    }
}
```

`PermissionServiceTest`:
```kotlin
package de.ciba.backend.permission.application

import de.ciba.backend.permission.PermissionLookupException
import de.ciba.backend.permission.Permissions
import de.ciba.backend.permission.application.port.outbound.PermissionStore
import io.kotest.assertions.throwables.shouldThrow
import io.kotest.matchers.shouldBe
import io.mockk.every
import io.mockk.justRun
import io.mockk.mockk
import io.mockk.verify
import org.junit.jupiter.api.Test

class PermissionServiceTest {
    private val store = mockk<PermissionStore>()
    private val service = PermissionService(store)

    @Test
    fun `getPermissions returns the permissions of the store`() {
        // given
        every { store.findPermissions("alice") } returns listOf("users:read")

        // when
        val permissions = service.getPermissions("alice")

        // then
        permissions shouldBe Permissions(listOf("users:read"), "alice")
    }

    @Test
    fun `getPermissions rejects a blank user id`() {
        // when / then
        shouldThrow<PermissionLookupException> { service.getPermissions(" ") }
    }

    @Test
    fun `setPermissions saves and returns the permissions`() {
        // given
        justRun { store.savePermissions("alice", listOf("users:write")) }

        // when
        val permissions = service.setPermissions("alice", listOf("users:write"))

        // then
        permissions shouldBe Permissions(listOf("users:write"), "alice")
        verify { store.savePermissions("alice", listOf("users:write")) }
    }

    @Test
    fun `setPermissions rejects a blank user id`() {
        // when / then
        shouldThrow<PermissionLookupException> { service.setPermissions("", emptyList()) }
    }
}
```

`PermissionCacheErrorHandlerTest`:
```kotlin
package de.ciba.backend.permission.config

import io.kotest.matchers.shouldBe
import io.micrometer.core.instrument.simple.SimpleMeterRegistry
import io.mockk.every
import io.mockk.mockk
import org.junit.jupiter.api.Test
import org.springframework.cache.Cache

class PermissionCacheErrorHandlerTest {
    private val registry = SimpleMeterRegistry()
    private val handler = PermissionCacheErrorHandler(registry)
    private val cache = mockk<Cache> { every { name } returns "permissions" }

    @Test
    fun `get and put errors are swallowed and counted`() {
        // when
        handler.handleCacheGetError(RuntimeException("down"), cache, "alice")
        handler.handleCachePutError(RuntimeException("down"), cache, "alice", null)

        // then
        registry.counter("ciba.permission.cache.errors", "cache", "permissions").count() shouldBe 2.0
    }
}
```

`PermissionCacheUnavailableTest` (Valkey unreachable; no Docker needed):
```kotlin
package de.ciba.backend.permission

import io.kotest.matchers.shouldBe
import org.junit.jupiter.api.Test
import org.springframework.beans.factory.annotation.Autowired
import org.springframework.modulith.test.ApplicationModuleTest
import org.springframework.test.context.TestPropertySource

@ApplicationModuleTest
@TestPropertySource(
    properties = [
        "spring.data.redis.port=1",
        "spring.session.redis.configure-action=none",
        "spring.autoconfigure.exclude=org.springframework.boot.jdbc.autoconfigure.DataSourceAutoConfiguration,org.springframework.boot.liquibase.autoconfigure.LiquibaseAutoConfiguration",
    ],
)
class PermissionCacheUnavailableTest {
    @Autowired
    private lateinit var getPermissionsUseCase: GetPermissionsUseCase

    @Test
    fun `permissions are read from the store when Valkey is down`() {
        // when
        val permissions = getPermissionsUseCase.getPermissions("alice")

        // then
        permissions shouldBe Permissions(listOf("events:read", "events:write", "users:read"), "alice")
    }
}
```
If the autoconfiguration class names differ in Boot 4.2, look them up in the Boot jars (`DataSourceAutoConfiguration`, `LiquibaseAutoConfiguration`) and fix the property.

- [ ] **Step 2: Run** `./gradlew test --tests 'de.ciba.backend.permission.*'` → FAIL (compile errors).

- [ ] **Step 3: Implement**

`Permissions.kt`:
```kotlin
package de.ciba.backend.permission

import java.io.Serializable

/** The permissions of a user; serializable, because they are cached in Valkey. */
data class Permissions(
    val permissions: List<String>,
    val userId: String,
) : Serializable
```

`PermissionLookupException.kt`:
```kotlin
package de.ciba.backend.permission

/** The permissions of a user could not be read or set, for example because the user id is blank. */
class PermissionLookupException(
    message: String,
    cause: Throwable? = null,
) : RuntimeException(message, cause)
```

`GetPermissionsUseCase.kt`:
```kotlin
package de.ciba.backend.permission

interface GetPermissionsUseCase {
    /** Returns the permissions of [userId]; throws a [PermissionLookupException] if they cannot be read. */
    fun getPermissions(userId: String): Permissions
}
```

`SetPermissionsUseCase.kt`:
```kotlin
package de.ciba.backend.permission

interface SetPermissionsUseCase {
    /** Replaces the permissions of [userId]; throws a [PermissionLookupException] if they cannot be set. */
    fun setPermissions(userId: String, permissions: List<String>): Permissions
}
```

`application/port/outbound/PermissionStore.kt`:
```kotlin
package de.ciba.backend.permission.application.port.outbound

interface PermissionStore {
    fun findPermissions(userId: String): List<String>

    fun savePermissions(userId: String, permissions: List<String>)
}
```

`application/PermissionService.kt`:
```kotlin
package de.ciba.backend.permission.application

import de.ciba.backend.permission.GetPermissionsUseCase
import de.ciba.backend.permission.PermissionLookupException
import de.ciba.backend.permission.Permissions
import de.ciba.backend.permission.SetPermissionsUseCase
import de.ciba.backend.permission.application.port.outbound.PermissionStore
import org.springframework.cache.annotation.CachePut
import org.springframework.cache.annotation.Cacheable
import org.springframework.stereotype.Service

/** Reads and sets permissions; results are cached in the cache [CACHE] per user id. */
@Service
class PermissionService(
    private val store: PermissionStore,
) : GetPermissionsUseCase,
    SetPermissionsUseCase {
    @Cacheable(CACHE)
    override fun getPermissions(userId: String): Permissions {
        requireUserId(userId)
        return Permissions(store.findPermissions(userId), userId)
    }

    @CachePut(CACHE, key = "#userId")
    override fun setPermissions(userId: String, permissions: List<String>): Permissions {
        requireUserId(userId)
        store.savePermissions(userId, permissions)
        return Permissions(permissions.toList(), userId)
    }

    private fun requireUserId(userId: String) {
        if (userId.isBlank()) {
            throw PermissionLookupException("user id is blank")
        }
    }

    companion object {
        const val CACHE = "permissions"
    }
}
```

`adapter/outbound/memory/InMemoryPermissionStore.kt`:
```kotlin
package de.ciba.backend.permission.adapter.outbound.memory

import de.ciba.backend.permission.application.port.outbound.PermissionStore
import org.springframework.stereotype.Component
import java.util.concurrent.ConcurrentHashMap

/**
 * Keeps the permissions set for users in memory; they are lost on restart. Users without set
 * permissions get [DEFAULT_PERMISSIONS].
 */
@Component
class InMemoryPermissionStore : PermissionStore {
    private val permissions = ConcurrentHashMap<String, List<String>>()

    override fun findPermissions(userId: String): List<String> = permissions[userId] ?: DEFAULT_PERMISSIONS

    override fun savePermissions(userId: String, permissions: List<String>) {
        this.permissions[userId] = permissions.toList()
    }

    private companion object {
        val DEFAULT_PERMISSIONS = listOf("events:read", "events:write", "users:read")
    }
}
```

`config/PermissionCacheErrorHandler.kt`:
```kotlin
package de.ciba.backend.permission.config

import io.github.oshai.kotlinlogging.KotlinLogging
import io.micrometer.core.instrument.MeterRegistry
import org.springframework.cache.Cache
import org.springframework.cache.interceptor.CacheErrorHandler

/** A failing cache does not fail the call: the error is logged and counted, the store is used. */
class PermissionCacheErrorHandler(
    private val registry: MeterRegistry,
) : CacheErrorHandler {
    override fun handleCacheGetError(exception: RuntimeException, cache: Cache, key: Any) = record(exception, cache, "get")

    override fun handleCachePutError(exception: RuntimeException, cache: Cache, key: Any, value: Any?) =
        record(exception, cache, "put")

    override fun handleCacheEvictError(exception: RuntimeException, cache: Cache, key: Any) = record(exception, cache, "evict")

    override fun handleCacheClearError(exception: RuntimeException, cache: Cache) = record(exception, cache, "clear")

    private fun record(exception: RuntimeException, cache: Cache, operation: String) {
        log.warn(exception) { "Cache [${cache.name}] failed on [$operation]" }
        registry.counter(METRIC, "cache", cache.name).increment()
    }

    private companion object {
        const val METRIC = "ciba.permission.cache.errors"
        val log = KotlinLogging.logger {}
    }
}
```

`config/PermissionCacheConfig.kt`:
```kotlin
package de.ciba.backend.permission.config

import io.micrometer.core.instrument.MeterRegistry
import org.springframework.cache.annotation.CachingConfigurer
import org.springframework.cache.annotation.EnableCaching
import org.springframework.cache.interceptor.CacheErrorHandler
import org.springframework.context.annotation.Configuration

@Configuration
@EnableCaching
class PermissionCacheConfig(
    private val registry: MeterRegistry,
) : CachingConfigurer {
    override fun errorHandler(): CacheErrorHandler = PermissionCacheErrorHandler(registry)
}
```

- [ ] **Step 4: Run** `./gradlew test --tests 'de.ciba.backend.*'` → PASS (includes `ModularityTest`).

- [ ] **Step 5: Commit** `feat(backend): add the permission module`

---

### Task 3: Module `dashboard`

**Files** (under `ciba-backend/src/main/kotlin/de/ciba/backend/dashboard/`):
- Create: `adapter/inbound/security/PermissionOidcUserService.kt`, `adapter/inbound/web/IndexController.kt`, `adapter/inbound/web/MeController.kt`, `adapter/inbound/web/MeResponse.kt`
- Create: `config/SecurityConfig.kt`, `config/KeycloakProperties.kt`, `config/KeycloakClientConfig.kt`
- Test (under `src/test/kotlin/de/ciba/backend/dashboard/`): `config/SecurityTestConfig.kt`, `config/KeycloakClientConfigTest.kt`, `adapter/inbound/security/PermissionOidcUserServiceTest.kt`, `adapter/inbound/web/IndexControllerTest.kt`, `adapter/inbound/web/MeControllerTest.kt`

**Interfaces:**
- Consumes: `de.ciba.backend.permission.GetPermissionsUseCase`, `PermissionLookupException`, `Permissions` (Task 2).
- Produces: `SecurityConfig` (bean `securityFilterChain`), `SecurityTestConfig` for other web tests (Task 4 imports it from `de.ciba.backend.dashboard.config` — test code only, not checked by Modulith verify).

- [ ] **Step 1: Port the dashboard sources and tests**

Copy from `ciba-dashboard/src/{main,test}/kotlin/de/ciba/dashboard/` the files `IndexController`, `MeController`, `MeResponse`, `PermissionOidcUserService`, `SecurityConfig` and the tests `IndexControllerTest`, `MeControllerTest`, `PermissionOidcUserServiceTest`, `SecurityTestConfig` into the matching packages under `de.ciba.backend.dashboard`, with these changes:
- package `de.ciba.dashboard.X` → `de.ciba.backend.dashboard.X`.
- Imports of `GetPermissionsUseCase`, `Permissions`, `PermissionLookupException` → `de.ciba.backend.permission.*`.
- `PermissionOidcUserService`: the catch logs `log.warn(e) { "Permission lookup failed on login" }` (no `reason`); KDoc says "from the permission module" instead of "from the permission service".
- `PermissionOidcUserServiceTest`: the failure case throws `PermissionLookupException("down")` (no `Reason` import).

- [ ] **Step 2: Failing test for the Keycloak client registration**

```kotlin
package de.ciba.backend.dashboard.config

import io.kotest.matchers.shouldBe
import org.junit.jupiter.api.Test

class KeycloakClientConfigTest {
    private val properties = KeycloakProperties(
        publicUrl = "http://localhost:8080",
        internalUrl = "http://keycloak:8080",
        realm = "ciba",
        clientId = "ciba-dashboard",
        clientSecret = "secret",
    )
    private val registration = KeycloakClientConfig()
        .clientRegistrationRepository(properties)
        .findByRegistrationId("keycloak")

    @Test
    fun `browser endpoints use the public url`() {
        // then
        val provider = registration.providerDetails
        provider.authorizationUri shouldBe "http://localhost:8080/realms/ciba/protocol/openid-connect/auth"
        provider.configurationMetadata["end_session_endpoint"] shouldBe
            "http://localhost:8080/realms/ciba/protocol/openid-connect/logout"
        provider.issuerUri shouldBe "http://localhost:8080/realms/ciba"
    }

    @Test
    fun `backchannel endpoints use the internal url`() {
        // then
        val provider = registration.providerDetails
        provider.tokenUri shouldBe "http://keycloak:8080/realms/ciba/protocol/openid-connect/token"
        provider.jwkSetUri shouldBe "http://keycloak:8080/realms/ciba/protocol/openid-connect/certs"
        provider.userInfoEndpoint.uri shouldBe "http://keycloak:8080/realms/ciba/protocol/openid-connect/userinfo"
    }

    @Test
    fun `client is registered with openid scopes`() {
        // then
        registration.clientId shouldBe "ciba-dashboard"
        registration.scopes shouldBe setOf("openid", "profile", "email")
    }
}
```

- [ ] **Step 3: Run** `./gradlew test --tests 'de.ciba.backend.dashboard.*'` → FAIL (KeycloakClientConfig missing).

- [ ] **Step 4: Implement**

`config/KeycloakProperties.kt`:
```kotlin
package de.ciba.backend.dashboard.config

import org.springframework.boot.context.properties.ConfigurationProperties

/**
 * Keycloak as seen by the browser ([publicUrl]) and by the backend ([internalUrl]); both are the
 * same outside of Docker.
 */
@ConfigurationProperties("ciba.keycloak")
data class KeycloakProperties(
    val publicUrl: String,
    val internalUrl: String,
    val realm: String,
    val clientId: String,
    val clientSecret: String,
)
```

`config/KeycloakClientConfig.kt`:
```kotlin
package de.ciba.backend.dashboard.config

import org.springframework.boot.context.properties.EnableConfigurationProperties
import org.springframework.context.annotation.Bean
import org.springframework.context.annotation.Configuration
import org.springframework.security.oauth2.client.registration.ClientRegistration
import org.springframework.security.oauth2.client.registration.ClientRegistrationRepository
import org.springframework.security.oauth2.client.registration.InMemoryClientRegistrationRepository
import org.springframework.security.oauth2.core.AuthorizationGrantType
import org.springframework.security.oauth2.core.ClientAuthenticationMethod
import org.springframework.security.oauth2.core.oidc.IdTokenClaimNames

/**
 * Registers Keycloak without OIDC discovery, so the browser and the backend can reach it under
 * different URLs. The issuer is set, so Spring still checks the `iss` claim of the ID token.
 */
@Configuration
@EnableConfigurationProperties(KeycloakProperties::class)
class KeycloakClientConfig {
    @Bean
    fun clientRegistrationRepository(properties: KeycloakProperties): ClientRegistrationRepository {
        val publicRealm = "${properties.publicUrl}/realms/${properties.realm}"
        val internalEndpoints = "${properties.internalUrl}/realms/${properties.realm}/protocol/openid-connect"
        val registration = ClientRegistration
            .withRegistrationId(REGISTRATION_ID)
            .clientId(properties.clientId)
            .clientSecret(properties.clientSecret)
            .clientAuthenticationMethod(ClientAuthenticationMethod.CLIENT_SECRET_BASIC)
            .authorizationGrantType(AuthorizationGrantType.AUTHORIZATION_CODE)
            .redirectUri("{baseUrl}/login/oauth2/code/{registrationId}")
            .scope("openid", "profile", "email")
            .issuerUri(publicRealm)
            .authorizationUri("$publicRealm/protocol/openid-connect/auth")
            .tokenUri("$internalEndpoints/token")
            .jwkSetUri("$internalEndpoints/certs")
            .userInfoUri("$internalEndpoints/userinfo")
            .userNameAttributeName(IdTokenClaimNames.SUB)
            .providerConfigurationMetadata(
                mapOf("end_session_endpoint" to "$publicRealm/protocol/openid-connect/logout"),
            ).build()
        return InMemoryClientRegistrationRepository(registration)
    }

    private companion object {
        const val REGISTRATION_ID = "keycloak"
    }
}
```

`SecurityTestConfig` keeps its own `clientRegistrationRepository` bean; `@WebMvcTest` does not load `KeycloakClientConfig`, so there is no clash.

- [ ] **Step 5: Run** `./gradlew test` → PASS (incl. `ModularityTest`: `dashboard` uses only the `permission` root package).

- [ ] **Step 6: Commit** `feat(backend): add the dashboard module`

---

### Task 4: Module `event` — storage and REST

**Files** (under `ciba-backend/src/main/kotlin/de/ciba/backend/event/`):
- Create: `UserEvent.kt`, `StoreUserEventUseCase.kt`, `FindUserEventsUseCase.kt` (module API)
- Create: `application/UserEventService.kt`, `application/port/outbound/UserEventRepository.kt`
- Create: `adapter/outbound/jdbc/JdbcUserEventRepository.kt`
- Create: `adapter/inbound/web/UserEventController.kt`, `adapter/inbound/web/UserEventResponse.kt`
- Create: `ciba-backend/src/main/resources/db/changelog/db.changelog-master.yaml`, `.../db/changelog/001-create-user-event.sql`, `.../db/changelog/002-index-user-event-realm-name-time.sql`
- Test: `src/test/kotlin/de/ciba/backend/event/application/UserEventServiceTest.kt`, `.../adapter/inbound/web/UserEventControllerTest.kt`, `.../adapter/outbound/jdbc/JdbcUserEventRepositoryTest.kt`, `src/test/resources/init-events-schema.sql`

**Interfaces:**
- Produces:
  - `data class UserEvent(val id: String, val time: Instant?, val type: String, val realmId: String?, val realmName: String?, val clientId: String?, val userId: String?, val sessionId: String?, val ipAddress: String?, val error: String?, val details: Map<String, String>)`
  - `interface StoreUserEventUseCase { fun storeUserEvent(event: UserEvent) }`
  - `interface FindUserEventsUseCase { fun findUserEvents(realm: String, days: Int): List<UserEvent> }`
  - `interface UserEventRepository { fun save(event: UserEvent); fun findSince(realm: String, since: Instant, limit: Int): List<UserEvent> }`

- [ ] **Step 1: Liquibase changelog**

`db.changelog-master.yaml`:
```yaml
databaseChangeLog:
  - include:
      file: db/changelog/001-create-user-event.sql
  - include:
      file: db/changelog/002-index-user-event-realm-name-time.sql
```

`001-create-user-event.sql`:
```sql
--liquibase formatted sql

--changeset ciba:001-create-user-event
CREATE TABLE user_event (
    id          text PRIMARY KEY,
    time        timestamptz,
    type        text NOT NULL,
    realm_id    text,
    realm_name  text,
    client_id   text,
    user_id     text,
    session_id  text,
    ip_address  text,
    error       text,
    details     jsonb,
    received_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX user_event_user_id_time ON user_event (user_id, time);
--rollback DROP TABLE user_event;
```

`002-index-user-event-realm-name-time.sql`:
```sql
--liquibase formatted sql

--changeset ciba:002-index-user-event-realm-name-time
CREATE INDEX user_event_realm_name_time ON user_event (realm_name, time);
--rollback DROP INDEX user_event_realm_name_time;
```

`src/test/resources/init-events-schema.sql`:
```sql
CREATE SCHEMA events;
```

- [ ] **Step 2: Failing tests**

`UserEventServiceTest`:
```kotlin
package de.ciba.backend.event.application

import de.ciba.backend.event.UserEvent
import de.ciba.backend.event.application.port.outbound.UserEventRepository
import io.kotest.matchers.shouldBe
import io.mockk.every
import io.mockk.justRun
import io.mockk.mockk
import io.mockk.verify
import org.junit.jupiter.api.Test
import java.time.Clock
import java.time.Instant
import java.time.ZoneOffset

class UserEventServiceTest {
    private val repository = mockk<UserEventRepository>()
    private val clock = Clock.fixed(Instant.parse("2026-12-15T10:00:00Z"), ZoneOffset.UTC)
    private val service = UserEventService(repository, clock)
    private val event = UserEvent("1", null, "LOGIN", null, "ciba", null, null, null, null, null, emptyMap())

    @Test
    fun `storeUserEvent saves the event`() {
        // given
        justRun { repository.save(event) }

        // when
        service.storeUserEvent(event)

        // then
        verify { repository.save(event) }
    }

    @Test
    fun `findUserEvents searches from the given days back, at most 1000`() {
        // given
        every { repository.findSince("ciba", Instant.parse("2026-12-08T10:00:00Z"), 1000) } returns listOf(event)

        // when
        val found = service.findUserEvents("ciba", 7)

        // then
        found shouldBe listOf(event)
    }
}
```

`UserEventControllerTest`:
```kotlin
package de.ciba.backend.event.adapter.inbound.web

import de.ciba.backend.dashboard.config.SecurityTestConfig
import de.ciba.backend.event.FindUserEventsUseCase
import de.ciba.backend.event.UserEvent
import io.mockk.every
import io.mockk.mockk
import org.junit.jupiter.api.Test
import org.junit.jupiter.params.ParameterizedTest
import org.junit.jupiter.params.provider.ValueSource
import org.springframework.beans.factory.annotation.Autowired
import org.springframework.boot.test.context.TestConfiguration
import org.springframework.boot.webmvc.test.autoconfigure.WebMvcTest
import org.springframework.context.annotation.Bean
import org.springframework.context.annotation.Import
import org.springframework.security.test.web.servlet.request.SecurityMockMvcRequestPostProcessors.oidcLogin
import org.springframework.test.json.JsonCompareMode
import org.springframework.test.web.servlet.MockMvc
import org.springframework.test.web.servlet.get
import java.time.Instant

@WebMvcTest(UserEventController::class)
@Import(SecurityTestConfig::class, UserEventControllerTest.Mocks::class)
class UserEventControllerTest {
    @TestConfiguration
    class Mocks {
        @Bean
        fun findUserEventsUseCase(): FindUserEventsUseCase = mockk()
    }

    @Autowired
    private lateinit var mockMvc: MockMvc

    @Autowired
    private lateinit var findUserEventsUseCase: FindUserEventsUseCase

    @Test
    fun `events returns the events of the realm, empty fields left out`() {
        // given
        every { findUserEventsUseCase.findUserEvents("ciba", 7) } returns listOf(
            UserEvent(
                "1", Instant.parse("2026-12-03T08:30:00Z"), "LOGIN_ERROR", null, "ciba", "ciba-dashboard",
                null, null, null, "invalid_user_credentials", mapOf("username" to "max"),
            ),
        )

        // when / then
        mockMvc
            .get("/api/events?realm=ciba") { with(oidcLogin()) }
            .andExpect {
                status { isOk() }
                content {
                    json(
                        """
                        [{"id":"1","time":"2026-12-03T08:30:00Z","type":"LOGIN_ERROR","realmName":"ciba",
                          "clientId":"ciba-dashboard","error":"invalid_user_credentials","details":{"username":"max"}}]
                        """,
                        JsonCompareMode.STRICT,
                    )
                }
            }
    }

    @Test
    fun `events passes days`() {
        // given
        every { findUserEventsUseCase.findUserEvents("ciba", 90) } returns emptyList()

        // when / then
        mockMvc
            .get("/api/events?realm=ciba&days=90") { with(oidcLogin()) }
            .andExpect {
                status { isOk() }
                content { json("[]") }
            }
    }

    @ParameterizedTest
    @ValueSource(strings = ["realm=ciba&days=0", "realm=ciba&days=91", "realm=ciba&days=abc", "realm=%20", "days=7"])
    fun `events rejects invalid parameters with 400`(query: String) {
        // when / then
        mockMvc
            .get("/api/events?$query") { with(oidcLogin()) }
            .andExpect { status { isBadRequest() } }
    }

    @Test
    fun `events returns 401 without login`() {
        // when / then
        mockMvc
            .get("/api/events?realm=ciba")
            .andExpect { status { isUnauthorized() } }
    }
}
```

`JdbcUserEventRepositoryTest`:
```kotlin
package de.ciba.backend.event.adapter.outbound.jdbc

import de.ciba.backend.event.UserEvent
import io.kotest.matchers.collections.shouldContainExactly
import io.kotest.matchers.shouldBe
import org.junit.jupiter.api.Test
import org.springframework.beans.factory.annotation.Autowired
import org.springframework.boot.jdbc.test.autoconfigure.JdbcTest
import org.springframework.boot.jdbc.test.autoconfigure.AutoConfigureTestDatabase
import org.springframework.boot.testcontainers.service.connection.ServiceConnection
import org.springframework.context.annotation.Import
import org.springframework.test.context.TestPropertySource
import org.testcontainers.junit.jupiter.Container
import org.testcontainers.junit.jupiter.Testcontainers
import org.testcontainers.postgresql.PostgreSQLContainer
import java.time.Instant

@JdbcTest
@AutoConfigureTestDatabase(replace = AutoConfigureTestDatabase.Replace.NONE)
@Import(JdbcUserEventRepository::class)
@Testcontainers(disabledWithoutDocker = true)
@TestPropertySource(properties = ["spring.liquibase.enabled=true"])
class JdbcUserEventRepositoryTest {
    @Autowired
    private lateinit var repository: JdbcUserEventRepository

    @Test
    fun `save and findSince round-trip all fields`() {
        // given
        val event = event("1", "2026-12-10T08:00:00Z").copy(
            realmId = "r", clientId = "c", userId = "u", sessionId = "s", ipAddress = "127.0.0.1",
            error = "e", details = mapOf("username" to "max"),
        )
        repository.save(event)

        // when
        val found = repository.findSince("ciba", Instant.parse("2026-12-01T00:00:00Z"), 1000)

        // then
        found shouldContainExactly listOf(event)
    }

    @Test
    fun `save ignores a duplicate id`() {
        // given
        repository.save(event("1", "2026-12-10T08:00:00Z"))

        // when
        repository.save(event("1", "2026-12-10T08:00:00Z").copy(type = "OTHER"))

        // then
        repository.findSince("ciba", Instant.EPOCH, 1000).map { it.type } shouldBe listOf("LOGIN")
    }

    @Test
    fun `findSince filters by realm and time, newest first, limited`() {
        // given
        repository.save(event("old", "2026-11-01T00:00:00Z"))
        repository.save(event("a", "2026-12-10T08:00:00Z"))
        repository.save(event("b", "2026-12-11T08:00:00Z"))
        repository.save(event("other", "2026-12-11T08:00:00Z").copy(realmName = "master"))

        // when
        val found = repository.findSince("ciba", Instant.parse("2026-12-01T00:00:00Z"), 1)

        // then
        found.map { it.id } shouldBe listOf("b")
    }

    @Test
    fun `an event without time and details is stored`() {
        // given
        repository.save(UserEvent("n", null, "LOGIN", null, "ciba", null, null, null, null, null, emptyMap()))

        // when / then
        repository.findSince("ciba", Instant.EPOCH, 1000) shouldBe emptyList()
    }

    private fun event(id: String, time: String) =
        UserEvent(id, Instant.parse(time), "LOGIN", null, "ciba", null, null, null, null, null, emptyMap())

    companion object {
        @Container
        @ServiceConnection
        @JvmStatic
        val postgres = PostgreSQLContainer("postgres:17").withInitScript("init-events-schema.sql")
    }
}
```
If `@JdbcTest`/`AutoConfigureTestDatabase` live in a different package or artifact in Boot 4.2 (`spring-boot-jdbc-test`), add the matching test starter `org.springframework.boot:spring-boot-starter-jdbc-test` to the catalog and fix the imports.

- [ ] **Step 3: Run** `./gradlew test --tests 'de.ciba.backend.event.*'` → FAIL (compile errors).

- [ ] **Step 4: Implement**

`UserEvent.kt`:
```kotlin
package de.ciba.backend.event

import java.time.Instant

/** A Keycloak user event; values Keycloak left out are null. */
data class UserEvent(
    val id: String,
    val time: Instant?,
    val type: String,
    val realmId: String?,
    val realmName: String?,
    val clientId: String?,
    val userId: String?,
    val sessionId: String?,
    val ipAddress: String?,
    val error: String?,
    val details: Map<String, String>,
)
```

`StoreUserEventUseCase.kt`:
```kotlin
package de.ciba.backend.event

interface StoreUserEventUseCase {
    /** Stores [event]; storing an event with the same id again leaves it unchanged. */
    fun storeUserEvent(event: UserEvent)
}
```

`FindUserEventsUseCase.kt`:
```kotlin
package de.ciba.backend.event

interface FindUserEventsUseCase {
    /** Returns the events of [realm] from the last [days] by event time, newest first, at most 1000. */
    fun findUserEvents(realm: String, days: Int): List<UserEvent>
}
```

`application/port/outbound/UserEventRepository.kt`:
```kotlin
package de.ciba.backend.event.application.port.outbound

import de.ciba.backend.event.UserEvent
import java.time.Instant

interface UserEventRepository {
    fun save(event: UserEvent)

    fun findSince(realm: String, since: Instant, limit: Int): List<UserEvent>
}
```

`application/UserEventService.kt`:
```kotlin
package de.ciba.backend.event.application

import de.ciba.backend.event.FindUserEventsUseCase
import de.ciba.backend.event.StoreUserEventUseCase
import de.ciba.backend.event.UserEvent
import de.ciba.backend.event.application.port.outbound.UserEventRepository
import org.springframework.stereotype.Service
import java.time.Clock
import java.time.Duration

@Service
class UserEventService(
    private val repository: UserEventRepository,
    private val clock: Clock,
) : StoreUserEventUseCase,
    FindUserEventsUseCase {
    override fun storeUserEvent(event: UserEvent) = repository.save(event)

    override fun findUserEvents(realm: String, days: Int): List<UserEvent> =
        repository.findSince(realm, clock.instant().minus(Duration.ofDays(days.toLong())), MAX_FOUND_EVENTS)

    private companion object {
        const val MAX_FOUND_EVENTS = 1000
    }
}
```
Add a `Clock` bean in `de.ciba.backend.event.config.EventConfig` (`@Configuration` with `@Bean fun clock(): Clock = Clock.systemUTC()`).

`adapter/outbound/jdbc/JdbcUserEventRepository.kt`:
```kotlin
package de.ciba.backend.event.adapter.outbound.jdbc

import de.ciba.backend.event.UserEvent
import de.ciba.backend.event.application.port.outbound.UserEventRepository
import org.springframework.jdbc.core.simple.JdbcClient
import org.springframework.stereotype.Repository
import tools.jackson.databind.json.JsonMapper
import tools.jackson.module.kotlin.readValue
import java.sql.ResultSet
import java.time.Instant
import java.time.OffsetDateTime
import java.time.ZoneOffset

/** The user events in the table `user_event`. */
@Repository
class JdbcUserEventRepository(
    private val jdbcClient: JdbcClient,
    private val jsonMapper: JsonMapper,
) : UserEventRepository {
    override fun save(event: UserEvent) {
        jdbcClient
            .sql(INSERT)
            .param("id", event.id)
            .param("time", event.time?.atOffset(ZoneOffset.UTC))
            .param("type", event.type)
            .param("realmId", event.realmId)
            .param("realmName", event.realmName)
            .param("clientId", event.clientId)
            .param("userId", event.userId)
            .param("sessionId", event.sessionId)
            .param("ipAddress", event.ipAddress)
            .param("error", event.error)
            .param("details", event.details.takeIf { it.isNotEmpty() }?.let(jsonMapper::writeValueAsString))
            .update()
    }

    override fun findSince(realm: String, since: Instant, limit: Int): List<UserEvent> =
        jdbcClient
            .sql(SELECT_SINCE)
            .param("realm", realm)
            .param("since", since.atOffset(ZoneOffset.UTC))
            .param("limit", limit)
            .query { rs, _ -> toUserEvent(rs) }
            .list()

    private fun toUserEvent(rs: ResultSet) =
        UserEvent(
            id = rs.getString("id"),
            time = rs.getObject("time", OffsetDateTime::class.java)?.toInstant(),
            type = rs.getString("type"),
            realmId = rs.getString("realm_id"),
            realmName = rs.getString("realm_name"),
            clientId = rs.getString("client_id"),
            userId = rs.getString("user_id"),
            sessionId = rs.getString("session_id"),
            ipAddress = rs.getString("ip_address"),
            error = rs.getString("error"),
            details = rs.getString("details")?.let { jsonMapper.readValue<Map<String, String>>(it) }.orEmpty(),
        )

    private companion object {
        const val INSERT = """
            INSERT INTO user_event (id, time, type, realm_id, realm_name, client_id, user_id, session_id, ip_address, error, details)
            VALUES (:id, :time, :type, :realmId, :realmName, :clientId, :userId, :sessionId, :ipAddress, :error, CAST(:details AS jsonb))
            ON CONFLICT (id) DO NOTHING
        """
        const val SELECT_SINCE = """
            SELECT id, time, type, realm_id, realm_name, client_id, user_id, session_id, ip_address, error, details
            FROM user_event
            WHERE realm_name = :realm AND time >= :since
            ORDER BY time DESC, id
            LIMIT :limit
        """
    }
}
```
If a null `:details`/`:time` fails with "could not determine data type", pass `java.sql.Types` explicitly via `.param(name, value, Types.VARCHAR)` / `Types.TIMESTAMP_WITH_TIMEZONE`.

`adapter/inbound/web/UserEventResponse.kt`:
```kotlin
package de.ciba.backend.event.adapter.inbound.web

import com.fasterxml.jackson.annotation.JsonInclude
import de.ciba.backend.event.UserEvent
import java.time.Instant

/** A user event in the HTTP API; empty fields are left out. */
@JsonInclude(JsonInclude.Include.NON_EMPTY)
data class UserEventResponse(
    val id: String,
    val time: Instant?,
    val type: String,
    val realmId: String?,
    val realmName: String?,
    val clientId: String?,
    val userId: String?,
    val sessionId: String?,
    val ipAddress: String?,
    val error: String?,
    val details: Map<String, String>,
) {
    companion object {
        fun of(event: UserEvent) =
            UserEventResponse(
                event.id, event.time, event.type, event.realmId, event.realmName, event.clientId,
                event.userId, event.sessionId, event.ipAddress, event.error, event.details,
            )
    }
}
```
`Instant` must serialize as ISO string (`2026-12-03T08:30:00Z`); Jackson 3 does this by default.

`adapter/inbound/web/UserEventController.kt`:
```kotlin
package de.ciba.backend.event.adapter.inbound.web

import de.ciba.backend.event.FindUserEventsUseCase
import org.springframework.http.HttpStatus
import org.springframework.web.bind.annotation.GetMapping
import org.springframework.web.bind.annotation.RequestParam
import org.springframework.web.bind.annotation.RestController
import org.springframework.web.server.ResponseStatusException

/** Serves the user events of a realm from the last days, newest first, at most 1000. */
@RestController
class UserEventController(
    private val findUserEventsUseCase: FindUserEventsUseCase,
) {
    @GetMapping("/api/events")
    fun events(
        @RequestParam realm: String,
        @RequestParam(defaultValue = "7") days: Int,
    ): List<UserEventResponse> {
        if (realm.isBlank()) {
            throw ResponseStatusException(HttpStatus.BAD_REQUEST, "realm is required")
        }
        if (days !in 1..MAX_DAYS) {
            throw ResponseStatusException(HttpStatus.BAD_REQUEST, "days must be a number between 1 and $MAX_DAYS")
        }
        return findUserEventsUseCase.findUserEvents(realm, days).map(UserEventResponse::of)
    }

    private companion object {
        const val MAX_DAYS = 90
    }
}
```

- [ ] **Step 5: Run** `./gradlew test` → PASS (with Docker: repository tests run; without: skipped).

- [ ] **Step 6: Commit** `feat(backend): store and serve the Keycloak user events`

---

### Task 5: Module `event` — NATS consumer

**Files** (under `ciba-backend/src/main/kotlin/de/ciba/backend/event/`):
- Create: `adapter/inbound/nats/UserEventMessage.kt`, `adapter/inbound/nats/UserEventMessageHandler.kt`, `adapter/inbound/nats/NatsUserEventConsumer.kt`
- Create: `config/EventConsumerProperties.kt`, `config/NatsConsumerConfig.kt`
- Test: `src/test/kotlin/de/ciba/backend/event/adapter/inbound/nats/UserEventMessageHandlerTest.kt`, `.../NatsUserEventConsumerTest.kt`

**Interfaces:**
- Consumes: `StoreUserEventUseCase`, `UserEvent` (Task 4).
- Produces: `UserEventMessageHandler.handle(message: io.nats.client.Message)`; `NatsUserEventConsumer : SmartLifecycle`.

- [ ] **Step 1: Failing tests**

`UserEventMessageHandlerTest`:
```kotlin
package de.ciba.backend.event.adapter.inbound.nats

import de.ciba.backend.event.StoreUserEventUseCase
import de.ciba.backend.event.UserEvent
import io.mockk.every
import io.mockk.justRun
import io.mockk.mockk
import io.mockk.slot
import io.mockk.verify
import io.nats.client.Message
import io.kotest.matchers.shouldBe
import org.junit.jupiter.api.Test
import tools.jackson.databind.json.JsonMapper
import tools.jackson.module.kotlin.kotlinModule
import java.time.Duration
import java.time.Instant

class UserEventMessageHandlerTest {
    private val storeUserEventUseCase = mockk<StoreUserEventUseCase>()
    private val jsonMapper = JsonMapper.builder().addModule(kotlinModule()).build()
    private val handler = UserEventMessageHandler(storeUserEventUseCase, jsonMapper)
    private val message = mockk<Message>(relaxed = true) { every { subject } returns "keycloak.event.user.LOGIN" }

    @Test
    fun `a user event is stored and acknowledged`() {
        // given
        every { message.data } returns """
            {"id":"1","time":1764750600000,"type":"LOGIN","realmName":"ciba","clientId":"ciba-dashboard",
             "userId":"u","details":{"username":"max"}}
        """.toByteArray()
        val stored = slot<UserEvent>()
        justRun { storeUserEventUseCase.storeUserEvent(capture(stored)) }

        // when
        handler.handle(message)

        // then
        stored.captured shouldBe UserEvent(
            "1", Instant.ofEpochMilli(1764750600000), "LOGIN", null, "ciba", "ciba-dashboard",
            "u", null, null, null, mapOf("username" to "max"),
        )
        verify { message.ack() }
    }

    @Test
    fun `unknown and missing fields are accepted`() {
        // given
        every { message.data } returns """{"id":"1","type":"LOGIN","unknown":true,"realmId":""}""".toByteArray()
        val stored = slot<UserEvent>()
        justRun { storeUserEventUseCase.storeUserEvent(capture(stored)) }

        // when
        handler.handle(message)

        // then
        stored.captured shouldBe UserEvent("1", null, "LOGIN", null, null, null, null, null, null, null, emptyMap())
        verify { message.ack() }
    }

    @Test
    fun `an unreadable message is terminated`() {
        // given
        every { message.data } returns "not json".toByteArray()

        // when
        handler.handle(message)

        // then
        verify { message.term() }
        verify(exactly = 0) { storeUserEventUseCase.storeUserEvent(any()) }
    }

    @Test
    fun `a message without id or type is terminated`() {
        // given
        every { message.data } returns """{"time":1}""".toByteArray()

        // when
        handler.handle(message)

        // then
        verify { message.term() }
    }

    @Test
    fun `a failed store is redelivered after 5 seconds`() {
        // given
        every { message.data } returns """{"id":"1","type":"LOGIN"}""".toByteArray()
        every { storeUserEventUseCase.storeUserEvent(any()) } throws RuntimeException("db down")

        // when
        handler.handle(message)

        // then
        verify { message.nakWithDelay(Duration.ofSeconds(5)) }
        verify(exactly = 0) { message.ack() }
    }
}
```

`NatsUserEventConsumerTest` (retry of the consumer setup, without NATS):
```kotlin
package de.ciba.backend.event.adapter.inbound.nats

import io.kotest.matchers.shouldBe
import org.junit.jupiter.api.Test
import java.time.Duration

class NatsUserEventConsumerTest {
    @Test
    fun `start retries until the stream exists`() {
        // given
        var attempts = 0
        val waits = mutableListOf<Duration>()

        // when
        val result = retryUntilSetUp(
            retryInterval = Duration.ofSeconds(5),
            isRunning = { true },
            sleep = { waits += it },
        ) {
            attempts++
            if (attempts < 3) throw IllegalStateException("stream not found")
            "consumer"
        }

        // then
        result shouldBe "consumer"
        waits shouldBe listOf(Duration.ofSeconds(5), Duration.ofSeconds(5))
    }

    @Test
    fun `retry stops when the app stops`() {
        // when
        val result = retryUntilSetUp<String>(Duration.ofSeconds(5), isRunning = { false }, sleep = {}) {
            throw IllegalStateException("stream not found")
        }

        // then
        result shouldBe null
    }
}
```

- [ ] **Step 2: Run** `./gradlew test --tests 'de.ciba.backend.event.adapter.inbound.nats.*'` → FAIL.

- [ ] **Step 3: Implement**

`adapter/inbound/nats/UserEventMessage.kt`:
```kotlin
package de.ciba.backend.event.adapter.inbound.nats

import com.fasterxml.jackson.annotation.JsonIgnoreProperties
import de.ciba.backend.event.UserEvent
import java.time.Instant

/** A Keycloak user event as published by the listener ciba-nats of ciba-keycloak. */
@JsonIgnoreProperties(ignoreUnknown = true)
data class UserEventMessage(
    val id: String,
    val time: Long? = null,
    val type: String,
    val realmId: String? = null,
    val realmName: String? = null,
    val clientId: String? = null,
    val userId: String? = null,
    val sessionId: String? = null,
    val ipAddress: String? = null,
    val error: String? = null,
    val details: Map<String, String>? = null,
) {
    fun toUserEvent() =
        UserEvent(
            id = id,
            time = time?.takeIf { it != 0L }?.let(Instant::ofEpochMilli),
            type = type,
            realmId = realmId?.ifEmpty { null },
            realmName = realmName?.ifEmpty { null },
            clientId = clientId?.ifEmpty { null },
            userId = userId?.ifEmpty { null },
            sessionId = sessionId?.ifEmpty { null },
            ipAddress = ipAddress?.ifEmpty { null },
            error = error?.ifEmpty { null },
            details = details.orEmpty(),
        )
}
```

`adapter/inbound/nats/UserEventMessageHandler.kt`:
```kotlin
package de.ciba.backend.event.adapter.inbound.nats

import de.ciba.backend.event.StoreUserEventUseCase
import io.github.oshai.kotlinlogging.KotlinLogging
import io.nats.client.Message
import tools.jackson.core.JacksonException
import tools.jackson.databind.json.JsonMapper
import tools.jackson.module.kotlin.readValue
import java.time.Duration

/**
 * Stores a user event and acknowledges it. An event that cannot be stored is redelivered after
 * [REDELIVERY_DELAY]; a message that is no user event is terminated, so it is not delivered again.
 */
class UserEventMessageHandler(
    private val storeUserEventUseCase: StoreUserEventUseCase,
    private val jsonMapper: JsonMapper,
) {
    fun handle(message: Message) {
        val event = try {
            jsonMapper.readValue<UserEventMessage>(message.data).toUserEvent()
        } catch (e: JacksonException) {
            log.warn(e) { "User event on [${message.subject}] not readable, dropped" }
            message.term()
            return
        }
        try {
            storeUserEventUseCase.storeUserEvent(event)
        } catch (e: RuntimeException) {
            log.warn(e) { "User event [${event.id}] not stored, redelivering in [$REDELIVERY_DELAY]" }
            message.nakWithDelay(REDELIVERY_DELAY)
            return
        }
        log.info { "User event [${event.id}] of type [${event.type}] in realm [${event.realmName}] stored" }
        message.ack()
    }

    private companion object {
        val REDELIVERY_DELAY: Duration = Duration.ofSeconds(5)
        val log = KotlinLogging.logger {}
    }
}
```
(A missing `id`/`type` makes the Kotlin module throw a `MismatchedInputException`, which is a `JacksonException` → term.)

`config/EventConsumerProperties.kt`:
```kotlin
package de.ciba.backend.event.config

import org.springframework.boot.context.properties.ConfigurationProperties

@ConfigurationProperties("ciba.events.consumer")
data class EventConsumerProperties(
    val enabled: Boolean,
    val url: String,
    val stream: String,
    val name: String,
)
```

`adapter/inbound/nats/NatsUserEventConsumer.kt`:
```kotlin
package de.ciba.backend.event.adapter.inbound.nats

import io.github.oshai.kotlinlogging.KotlinLogging
import io.nats.client.Connection
import io.nats.client.ConsumerContext
import io.nats.client.MessageConsumer
import io.nats.client.Nats
import io.nats.client.Options
import io.nats.client.api.AckPolicy
import io.nats.client.api.ConsumerConfiguration
import io.nats.client.api.DeliverPolicy
import org.springframework.context.SmartLifecycle
import java.time.Duration

/**
 * Reads the Keycloak user events through a durable JetStream consumer, so after a restart it
 * continues where it stopped. NATS or the stream missing at start does not stop the app: the
 * client reconnects, and the consumer is set up as soon as the stream exists.
 */
class NatsUserEventConsumer(
    private val url: String,
    private val stream: String,
    private val consumerName: String,
    private val handler: UserEventMessageHandler,
) : SmartLifecycle {
    @Volatile
    private var running = false
    private var connection: Connection? = null
    private var messageConsumer: MessageConsumer? = null
    private var setUpThread: Thread? = null

    override fun start() {
        running = true
        setUpThread = Thread.ofVirtual().name("nats-user-event-consumer").start(::consume)
    }

    override fun stop() {
        running = false
        setUpThread?.interrupt()
        messageConsumer?.stop()
        connection?.drain(DRAIN_TIMEOUT)
        log.info { "NATS consumer stopped" }
    }

    override fun isRunning() = running

    private fun consume() {
        val options = Options.builder()
            .server(url)
            .connectionName("ciba-backend")
            .maxReconnects(-1)
            .build()
        val conn = Nats.connectReconnectOnConnect(options)
        connection = conn
        val context = retryUntilSetUp(RETRY_INTERVAL, { running }, Thread::sleep) { setUpConsumer(conn) } ?: return
        messageConsumer = context.consume(handler::handle)
        log.info { "NATS consumer [$consumerName] on stream [$stream] started" }
    }

    private fun setUpConsumer(conn: Connection): ConsumerContext {
        val config = ConsumerConfiguration.builder()
            .durable(consumerName)
            .filterSubject(USER_EVENT_SUBJECTS)
            .ackPolicy(AckPolicy.Explicit)
            .deliverPolicy(DeliverPolicy.All)
            .build()
        conn.jetStreamManagement().addOrUpdateConsumer(stream, config)
        return conn.getConsumerContext(stream, consumerName)
    }

    private companion object {
        const val USER_EVENT_SUBJECTS = "keycloak.event.user.>"
        val RETRY_INTERVAL: Duration = Duration.ofSeconds(5)
        val DRAIN_TIMEOUT: Duration = Duration.ofSeconds(10)
        val log = KotlinLogging.logger {}
    }
}

/** Calls [setUp] until it succeeds, waiting [retryInterval] between tries; null once [isRunning] is false. */
internal fun <T> retryUntilSetUp(
    retryInterval: Duration,
    isRunning: () -> Boolean,
    sleep: (Duration) -> Unit,
    setUp: () -> T,
): T? {
    while (isRunning()) {
        try {
            return setUp()
        } catch (e: Exception) {
            KotlinLogging.logger {}.warn { "NATS consumer not set up, retrying in [$retryInterval]: ${e.message}" }
            try {
                sleep(retryInterval)
            } catch (_: InterruptedException) {
                return null
            }
        }
    }
    return null
}
```
If `Nats.connectReconnectOnConnect` or `conn.getConsumerContext` have other names in jnats 2.27.0, look them up in the jar (`Nats`, `Connection`, `StreamContext.getConsumerContext`) and adapt.

`config/NatsConsumerConfig.kt`:
```kotlin
package de.ciba.backend.event.config

import de.ciba.backend.event.StoreUserEventUseCase
import de.ciba.backend.event.adapter.inbound.nats.NatsUserEventConsumer
import de.ciba.backend.event.adapter.inbound.nats.UserEventMessageHandler
import org.springframework.boot.autoconfigure.condition.ConditionalOnBooleanProperty
import org.springframework.boot.context.properties.EnableConfigurationProperties
import org.springframework.context.annotation.Bean
import org.springframework.context.annotation.Configuration
import tools.jackson.databind.json.JsonMapper

@Configuration
@EnableConfigurationProperties(EventConsumerProperties::class)
@ConditionalOnBooleanProperty("ciba.events.consumer.enabled")
class NatsConsumerConfig {
    @Bean
    fun natsUserEventConsumer(
        properties: EventConsumerProperties,
        storeUserEventUseCase: StoreUserEventUseCase,
        jsonMapper: JsonMapper,
    ) = NatsUserEventConsumer(
        url = properties.url,
        stream = properties.stream,
        consumerName = properties.name,
        handler = UserEventMessageHandler(storeUserEventUseCase, jsonMapper),
    )
}
```

- [ ] **Step 4: Run** `./gradlew test` → PASS.

- [ ] **Step 5: Commit** `feat(backend): consume the Keycloak user events from NATS`

---

### Task 6: Infrastructure, removal of the old projects, docs

**Files:**
- Modify: `docker-compose.yaml`, `prometheus/prometheus.yml`, `README.md`, `AGENTS.md`
- Create: `ciba-backend/README.md`
- Delete: `ciba-event-service/`, `ciba-user-permission-service/`, `ciba-protobuf/`, everything in `ciba-dashboard/` except `ciba-dashboard/frontend/`
- Check: `grep -rn "ciba-event-service\|ciba-user-permission-service\|ciba-protobuf\|9082\|8083" --exclude-dir=node_modules --exclude-dir=docs .` → only intended hits remain (e.g. `ciba-keycloak` text that names the consumer of the stream must now say `ciba-backend`).

- [ ] **Step 1: `docker-compose.yaml`**
  - Remove services `ciba-event-service`, `ciba-user-permission-service`.
  - `keycloak.environment` add `KC_HOSTNAME: http://localhost:8080` and `KC_HOSTNAME_BACKCHANNEL_DYNAMIC: "true"`.
  - Add:
```yaml
  ciba-backend:
    build: ./ciba-backend
    environment:
      KEYCLOAK_PUBLIC_URL: http://localhost:8080
      KEYCLOAK_INTERNAL_URL: http://keycloak:8080
      VALKEY_HOST: valkey
      DATABASE_URL: jdbc:postgresql://postgres:5432/ciba
      NATS_URL: nats://nats:4222
    ports:
      - "8081:8081"
    depends_on:
      postgres:
        condition: service_healthy
      nats:
        condition: service_healthy
      valkey:
        condition: service_healthy
      keycloak:
        condition: service_started
```
  - `prometheus.depends_on`: `ciba-backend` instead of `ciba-event-service`; drop `extra_hosts`.

- [ ] **Step 2: `prometheus/prometheus.yml`** — one job:
```yaml
  - job_name: ciba-backend
    metrics_path: /actuator/prometheus
    static_configs:
      - targets: ["ciba-backend:8081"]
```

- [ ] **Step 3: Delete the old projects**
```bash
git rm -r -q ciba-event-service ciba-user-permission-service ciba-protobuf
git ls-files ciba-dashboard | grep -v '^ciba-dashboard/frontend/' | xargs git rm -q
```
Then `ls -a ciba-dashboard` shows only `frontend` (plus untracked build dirs, remove them with `rm -rf ciba-dashboard/build ciba-dashboard/.gradle ciba-dashboard/.kotlin`).

- [ ] **Step 4: Docs**
  - `ciba-backend/README.md`: purpose; modules (`permission`, `event`, `dashboard`) with their API; endpoints (`GET /`, `GET /api/me`, `GET /api/events?realm&days`, actuator); config table with every env var from `application.yml`; run (`docker compose up -d` or `./gradlew bootRun` with infra from compose); build/test commands; Liquibase changelog location; Modulith docs in `build/spring-modulith-docs`.
  - Root `README.md`: project list and local run: dashboard/event/permission sections replaced by `ciba-backend`; ports 8082/8083/9082 gone; frontend note: `ciba-dashboard/frontend` is currently not built or served.
  - `AGENTS.md`: project list → `ciba-keycloak`, `ciba-backend`, `ciba-dashboard/frontend`; VERIFY_CMDS: drop Go and protobuf sections, `ciba-backend` with `./gradlew build` and one test `./gradlew test --tests 'de.ciba.backend.ModularityTest'`; frontend section stays (path `ciba-dashboard/frontend`, note it is not built by Gradle anymore); protected zones: replace the event-service migration and protobuf rules by `ciba-backend/src/main/resources/db/changelog/`: never change a changeset that is on `main`, add a new one; drop swag rule; skills: drop `go-conventions`.

- [ ] **Step 5: Verify** — `cd ciba-backend && ./gradlew build` → BUILD SUCCESSFUL; `docker compose config -q` → no output; `gitleaks git --staged` (or report not run).

- [ ] **Step 6: Commit** `refactor: replace dashboard, event and permission services by ciba-backend`

---

### Task 7: Run it end to end

- [ ] `docker compose down -v && docker compose up -d --build` (the realm must be applied again: `ciba-keycloak/terraform/environments/local`, terragrunt apply, as in the root README).
- [ ] `curl -s localhost:8081/actuator/health` → `{"status":"UP"...}`.
- [ ] `docker compose logs ciba-backend | grep "NATS consumer"` → consumer started.
- [ ] Log in at `http://localhost:8081/api/me` as `max.mustermann` / `123456` → JSON with the three default permissions; then `http://localhost:8081/api/events?realm=ciba` → contains the `LOGIN` event.
- [ ] Report results; fix and commit if anything fails.
