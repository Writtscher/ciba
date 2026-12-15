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
