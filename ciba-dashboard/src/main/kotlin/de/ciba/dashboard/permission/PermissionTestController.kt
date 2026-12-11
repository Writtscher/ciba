package de.ciba.dashboard.permission

import ciba.permission.v1.PermissionServiceGrpc.PermissionServiceBlockingStub
import ciba.permission.v1.getPermissionsRequest
import io.github.oshai.kotlinlogging.KotlinLogging
import io.grpc.Status
import io.grpc.StatusRuntimeException
import org.springframework.http.HttpStatus
import org.springframework.http.ResponseEntity
import org.springframework.web.bind.annotation.ExceptionHandler
import org.springframework.web.bind.annotation.GetMapping
import org.springframework.web.bind.annotation.PathVariable
import org.springframework.web.bind.annotation.RestController

/**
 * Test endpoint: reads the permissions of a user from ciba-user-permission-service over gRPC.
 * gRPC errors become HTTP errors: `INVALID_ARGUMENT` 400, `UNAVAILABLE` 503, everything else 502.
 */
@RestController
class PermissionTestController(
    private val permissionService: PermissionServiceBlockingStub,
) {
    @GetMapping("/api/test/permissions/{userId}")
    fun getPermissions(
        @PathVariable userId: String,
    ): PermissionsResponse {
        val response = permissionService.getPermissions(getPermissionsRequest { this.userId = userId })
        return PermissionsResponse(response.permissionsList, response.userId)
    }

    @ExceptionHandler(StatusRuntimeException::class)
    fun handleGrpcError(e: StatusRuntimeException): ResponseEntity<String> {
        log.warn(e) { "Permission service call failed, status: [${e.status.code}]" }
        val status = when (e.status.code) {
            Status.Code.INVALID_ARGUMENT -> HttpStatus.BAD_REQUEST
            Status.Code.UNAVAILABLE -> HttpStatus.SERVICE_UNAVAILABLE
            else -> HttpStatus.BAD_GATEWAY
        }
        return ResponseEntity.status(status).body(e.status.description.orEmpty())
    }

    private companion object {
        val log = KotlinLogging.logger {}
    }
}
