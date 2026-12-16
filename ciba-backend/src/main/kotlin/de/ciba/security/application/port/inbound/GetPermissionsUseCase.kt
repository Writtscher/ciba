package de.ciba.security.application.port.inbound

import de.ciba.security.domain.Permissions

interface GetPermissionsUseCase {
    fun getPermissions(userId: String): Permissions
}
