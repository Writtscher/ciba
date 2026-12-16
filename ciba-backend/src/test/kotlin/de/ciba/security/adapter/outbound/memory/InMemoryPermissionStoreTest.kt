package de.ciba.security.adapter.outbound.memory

import de.ciba.security.domain.Permission
import io.kotest.matchers.collections.shouldContainExactly
import org.junit.jupiter.api.Test

class InMemoryPermissionStoreTest {
    private val store = InMemoryPermissionStore()

    @Test
    fun `findPermissions returns the defaults for an unknown user`() {
        // when
        val permissions = store.findPermissions("alice")

        // then
        permissions shouldContainExactly listOf(Permission.ACCOUNT_READ, Permission.ACCOUNT_WRITE)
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
