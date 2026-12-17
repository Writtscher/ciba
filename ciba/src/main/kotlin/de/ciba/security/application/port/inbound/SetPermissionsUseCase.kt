package de.ciba.security.application.port.inbound

import de.ciba.security.domain.PermissionLookupException
import de.ciba.security.domain.Permissions

interface SetPermissionsUseCase {
    /** Replaces the permissions of [userId]; throws a [PermissionLookupException] if they cannot be set. */
    fun setPermissions(userId: String, permissions: List<String>): Permissions
}
