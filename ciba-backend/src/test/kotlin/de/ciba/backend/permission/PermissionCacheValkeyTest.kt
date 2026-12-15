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

@ApplicationModuleTest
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
        cacheManager.getCache("permissions")?.get("bob")?.get() shouldBe Permissions(defaults, "bob")
        errorCount() shouldBe 0.0
    }

    @Test
    fun `setPermissions replaces the cached value`() {
        // given
        getPermissionsUseCase.getPermissions("alice")

        // when
        setPermissionsUseCase.setPermissions("alice", listOf("users:write"))

        // then
        getPermissionsUseCase.getPermissions("alice") shouldBe Permissions(listOf("users:write"), "alice")
        errorCount() shouldBe 0.0
    }

    private fun errorCount() = meterRegistry.find("ciba.permission.cache.errors").counters().sumOf { it.count() }

    companion object {
        @Container
        @ServiceConnection(name = "redis")
        @JvmStatic
        val valkey = GenericContainer("valkey/valkey:8-alpine").withExposedPorts(6379)
    }
}
