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
