package de.ciba.dashboard.application.port.inbound

import de.ciba.dashboard.domain.Permissions

interface GetPermissionsUseCase {
    /** Returns the permissions of [userId]; throws a `PermissionLookupException` if they cannot be read. */
    fun getPermissions(userId: String): Permissions
}
