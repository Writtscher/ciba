package de.ciba.backend.permission

interface GetPermissionsUseCase {
    /** Returns the permissions of [userId]; throws a [PermissionLookupException] if they cannot be read. */
    fun getPermissions(userId: String): Permissions
}
