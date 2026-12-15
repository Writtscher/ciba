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
