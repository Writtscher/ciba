package de.ciba.dashboard.adapter.inbound.web

import de.ciba.dashboard.application.port.inbound.GetPermissionsUseCase
import de.ciba.dashboard.domain.PermissionLookupException
import de.ciba.dashboard.domain.PermissionLookupException.Reason
import io.github.oshai.kotlinlogging.KotlinLogging
import org.springframework.http.HttpStatus
import org.springframework.http.ResponseEntity
import org.springframework.web.bind.annotation.ExceptionHandler
import org.springframework.web.bind.annotation.GetMapping
import org.springframework.web.bind.annotation.PathVariable
import org.springframework.web.bind.annotation.RestController

/**
 * Test endpoint: returns the permissions of a user. A failed lookup becomes 400 for an invalid
 * request, 503 if the permission service is unreachable and 502 for any other failure.
 */
@RestController
class PermissionTestController(
    private val getPermissionsUseCase: GetPermissionsUseCase,
) {
    @GetMapping("/api/test/permissions/{userId}")
    fun getPermissions(
        @PathVariable userId: String,
    ): PermissionsResponse {
        val permissions = getPermissionsUseCase.getPermissions(userId)
        return PermissionsResponse(permissions.permissions, permissions.userId)
    }

    @ExceptionHandler(PermissionLookupException::class)
    fun handleLookupError(e: PermissionLookupException): ResponseEntity<String> {
        log.warn(e) { "Permission lookup failed, reason: [${e.reason}]" }
        val status =
            when (e.reason) {
                Reason.INVALID_REQUEST -> HttpStatus.BAD_REQUEST
                Reason.UNAVAILABLE -> HttpStatus.SERVICE_UNAVAILABLE
                Reason.FAILED -> HttpStatus.BAD_GATEWAY
            }
        return ResponseEntity.status(status).body(e.message.orEmpty())
    }

    private companion object {
        val log = KotlinLogging.logger {}
    }
}
