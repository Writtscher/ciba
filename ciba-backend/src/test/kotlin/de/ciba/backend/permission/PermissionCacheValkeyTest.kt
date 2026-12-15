package de.ciba.backend.permission

import io.kotest.matchers.shouldBe
import io.micrometer.core.instrument.MeterRegistry
import org.junit.jupiter.api.Test
import org.springframework.beans.factory.annotation.Autowired
import org.springframework.boot.testcontainers.service.connection.ServiceConnection
import org.springframework.cache.CacheManager
import org.springframework.modulith.test.ApplicationModuleTest
import org.springframework.test.context.TestPropertySource
import org.testcontainers.containers.GenericContainer
import org.testcontainers.junit.jupiter.Container
import org.testcontainers.junit.jupiter.Testcontainers
import java.time.Duration

@ApplicationModuleTest(extraIncludes = ["config"])
@Testcontainers(disabledWithoutDocker = true)
@TestPropertySource(
    properties = [
        "spring.session.data.redis.configure-action=none",
        "spring.autoconfigure.exclude=org.springframework.boot.jdbc.autoconfigure.DataSourceAutoConfiguration,org.springframework.boot.liquibase.autoconfigure.LiquibaseAutoConfiguration",
    ],
)
class PermissionCacheValkeyTest {
    @Autowired
    private lateinit var cacheManager: CacheManager

    @Autowired
    private lateinit var getPermissionsUseCase: GetPermissionsUseCase

    @Autowired
    private lateinit var meterRegistry: MeterRegistry

    @Autowired
    private lateinit var setPermissionsUseCase: SetPermissionsUseCase

    @Test
    fun `getPermissions stores the result in the Valkey cache`() {
        // given
        val defaults = listOf("events:read", "events:write", "users:read")

        // when
        getPermissionsUseCase.getPermissions("bob")

        // then
        awaitCached("bob") shouldBe Permissions(defaults, "bob")
        errorCount() shouldBe 0.0
    }

    @Test
    fun `setPermissions replaces the cached value`() {
        // given
        getPermissionsUseCase.getPermissions("alice")
        awaitCached("alice") shouldBe Permissions(listOf("events:read", "events:write", "users:read"), "alice")

        // when
        setPermissionsUseCase.setPermissions("alice", listOf("users:write"))

        // then
        getPermissionsUseCase.getPermissions("alice") shouldBe Permissions(listOf("users:write"), "alice")
        errorCount() shouldBe 0.0
    }

    /** Redis writes cache entries asynchronously, so a just cached value shows up shortly after. */
    private fun awaitCached(userId: String): Any? {
        val deadline = System.nanoTime() + CACHE_WRITE_TIMEOUT.toNanos()
        while (System.nanoTime() < deadline) {
            cacheManager.getCache("permissions")?.get(userId)?.get()?.let { return it }
            Thread.sleep(POLL_INTERVAL.toMillis())
        }
        return null
    }

    private fun errorCount() = meterRegistry.find("ciba.cache.errors").counters().sumOf { it.count() }

    companion object {
        private val CACHE_WRITE_TIMEOUT: Duration = Duration.ofSeconds(2)
        private val POLL_INTERVAL: Duration = Duration.ofMillis(20)

        @Container
        @ServiceConnection(name = "redis")
        @JvmStatic
        val valkey = GenericContainer("valkey/valkey:8-alpine").withExposedPorts(6379)
    }
}
