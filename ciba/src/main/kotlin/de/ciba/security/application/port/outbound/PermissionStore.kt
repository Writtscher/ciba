package de.ciba.security.application.port.outbound

interface PermissionStore {
    fun findPermissions(userId: String): List<String>

    fun savePermissions(userId: String, permissions: List<String>)
}
