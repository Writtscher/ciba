package de.ciba.dashboard.application.port.outbound

import de.ciba.dashboard.domain.Permissions

interface LoadPermissionsPort {
    fun loadPermissions(userId: String): Permissions
}
