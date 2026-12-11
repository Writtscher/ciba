package de.ciba.dashboard.adapter.outbound.grpc

import ciba.permission.v1.PermissionServiceGrpc.PermissionServiceBlockingStub
import ciba.permission.v1.getPermissionsRequest
import de.ciba.dashboard.application.port.outbound.LoadPermissionsPort
import de.ciba.dashboard.domain.PermissionLookupException
import de.ciba.dashboard.domain.PermissionLookupException.Reason
import de.ciba.dashboard.domain.Permissions
import io.grpc.Status
import io.grpc.StatusRuntimeException
import org.springframework.stereotype.Component

/**
 * Reads permissions from the `PermissionService` of ciba-user-permission-service. A gRPC error
 * becomes a [PermissionLookupException]: `INVALID_ARGUMENT` an invalid request, `UNAVAILABLE`
 * an unreachable service, any other status a failure.
 */
@Component
class PermissionServiceGrpcAdapter(
    private val permissionService: PermissionServiceBlockingStub,
) : LoadPermissionsPort {
    override fun loadPermissions(userId: String): Permissions {
        val response = try {
            permissionService.getPermissions(getPermissionsRequest { this.userId = userId })
        } catch (e: StatusRuntimeException) {
            throw PermissionLookupException(e.status.description.orEmpty(), e, reasonOf(e.status.code))
        }
        return Permissions(response.permissionsList, response.userId)
    }

    private fun reasonOf(code: Status.Code): Reason =
        when (code) {
            Status.Code.INVALID_ARGUMENT -> Reason.INVALID_REQUEST
            Status.Code.UNAVAILABLE -> Reason.UNAVAILABLE
            else -> Reason.FAILED
        }
}
