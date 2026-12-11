package de.ciba.dashboard.application

import de.ciba.dashboard.application.port.inbound.GetPermissionsUseCase
import de.ciba.dashboard.application.port.outbound.LoadPermissionsPort
import de.ciba.dashboard.domain.Permissions
import org.springframework.stereotype.Service

@Service
class GetPermissionsService(
    private val loadPermissionsPort: LoadPermissionsPort,
) : GetPermissionsUseCase {
    override fun getPermissions(userId: String): Permissions = loadPermissionsPort.loadPermissions(userId)
}
