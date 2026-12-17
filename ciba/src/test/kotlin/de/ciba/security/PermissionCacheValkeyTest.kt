package de.ciba.security

import de.ciba.security.application.port.inbound.GetPermissionsUseCase
import de.ciba.security.application.port.inbound.SetPermissionsUseCase
import de.ciba.security.domain.Permission
import de.ciba.security.domain.Permissions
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
        val defaults = listOf(Permission.ACCOUNT_READ, Permission.ACCOUNT_WRITE)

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
        awaitCached("alice") shouldBe Permissions(listOf(Permission.ACCOUNT_READ, Permission.ACCOUNT_WRITE), "alice")

        // when
        setPermissionsUseCase.setPermissions("alice", listOf("users:write"))

        // then
        val expected = Permissions(listOf("users:write"), "alice")
        awaitValue(expected) { getPermissionsUseCase.getPermissions("alice") } shouldBe expected
        errorCount() shouldBe 0.0
    }

    /** Redis writes cache entries asynchronously, so a just cached value shows up shortly after. */
    private fun awaitCached(userId: String): Any? = awaitValue(null) { cacheManager.getCache("permissions")?.get(userId)?.get() }

    /**
     * Polls [read] until it returns [expected], or any non-null value if [expected] is null; Redis
     * writes and evicts asynchronously. Returns the last value read.
     */
    private fun awaitValue(expected: Any?, read: () -> Any?): Any? {
        val deadline = System.nanoTime() + CACHE_WRITE_TIMEOUT.toNanos()
        var value = read()
        while (System.nanoTime() < deadline && (if (expected == null) value == null else value != expected)) {
            Thread.sleep(POLL_INTERVAL.toMillis())
            value = read()
        }
        return value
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
