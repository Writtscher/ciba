package de.ciba.security.adapter.outbound.memory

import de.ciba.security.application.port.outbound.PermissionStore
import de.ciba.security.domain.Permission
import org.springframework.stereotype.Component
import java.util.concurrent.ConcurrentHashMap

@Component
class InMemoryPermissionStore : PermissionStore {
    private val permissions = ConcurrentHashMap<String, List<String>>()

    override fun findPermissions(userId: String): List<String> = permissions[userId] ?: DEFAULT_PERMISSIONS

    override fun savePermissions(userId: String, permissions: List<String>) {
        this.permissions[userId] = permissions.toList()
    }

    private companion object {
        val DEFAULT_PERMISSIONS = listOf(Permission.ACCOUNT_READ, Permission.ACCOUNT_WRITE)
    }
}
