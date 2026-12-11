package de.ciba.dashboard.application

import de.ciba.dashboard.application.port.outbound.LoadPermissionsPort
import de.ciba.dashboard.domain.Permissions
import io.kotest.matchers.shouldBe
import io.mockk.every
import io.mockk.mockk
import org.junit.jupiter.api.Test

class GetPermissionsServiceTest {
    private val loadPermissionsPort = mockk<LoadPermissionsPort>()
    private val service = GetPermissionsService(loadPermissionsPort)

    @Test
    fun `getPermissions returns the permissions of the port`() {
        // given
        every { loadPermissionsPort.loadPermissions("alice") } returns Permissions(listOf("users:read"), "alice")

        // when
        val permissions = service.getPermissions("alice")

        // then
        permissions shouldBe Permissions(listOf("users:read"), "alice")
    }
}
