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
