package de.ciba.security

import de.ciba.security.application.port.inbound.GetPermissionsUseCase
import de.ciba.security.domain.Permission
import de.ciba.security.domain.Permissions
import io.kotest.matchers.doubles.shouldBeGreaterThan
import io.kotest.matchers.shouldBe
import io.micrometer.core.instrument.MeterRegistry
import org.junit.jupiter.api.Test
import org.springframework.beans.factory.annotation.Autowired
import org.springframework.modulith.test.ApplicationModuleTest
import org.springframework.test.context.TestPropertySource

@ApplicationModuleTest(extraIncludes = ["config"])
@TestPropertySource(
    properties = [
        "spring.session.data.redis.configure-action=none",
        "spring.data.redis.port=1",
        "spring.autoconfigure.exclude=org.springframework.boot.jdbc.autoconfigure.DataSourceAutoConfiguration,org.springframework.boot.liquibase.autoconfigure.LiquibaseAutoConfiguration",
    ],
)
class PermissionCacheUnavailableTest {
    @Autowired
    private lateinit var getPermissionsUseCase: GetPermissionsUseCase

    @Autowired
    private lateinit var meterRegistry: MeterRegistry

    @Test
    fun `permissions are read from the store when Valkey is down`() {
        // when
        val permissions = getPermissionsUseCase.getPermissions("alice")

        // then
        permissions shouldBe Permissions(listOf(Permission.ACCOUNT_READ, Permission.ACCOUNT_WRITE), "alice")
        meterRegistry
            .get("ciba.cache.errors")
            .tag("cache", "permissions")
            .counter()
            .count() shouldBeGreaterThan 0.0
    }
}
