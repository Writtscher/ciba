package de.ciba.backend.permission

interface SetPermissionsUseCase {
    /** Replaces the permissions of [userId]; throws a [PermissionLookupException] if they cannot be set. */
    fun setPermissions(userId: String, permissions: List<String>): Permissions
}
