package de.ciba.backend.permission.application.port.outbound

interface PermissionStore {
    fun findPermissions(userId: String): List<String>

    fun savePermissions(userId: String, permissions: List<String>)
}
