package de.ciba.dashboard.adapter.outbound.grpc

import ciba.permission.v1.PermissionServiceGrpc.PermissionServiceBlockingStub
import ciba.permission.v1.getPermissionsRequest
import de.ciba.dashboard.application.port.outbound.LoadPermissionsPort
import de.ciba.dashboard.config.PermissionServiceResilienceProperties
import de.ciba.dashboard.domain.PermissionLookupException
import de.ciba.dashboard.domain.PermissionLookupException.Reason
import de.ciba.dashboard.domain.Permissions
import io.github.resilience4j.circuitbreaker.CallNotPermittedException
import io.github.resilience4j.circuitbreaker.CircuitBreaker
import io.github.resilience4j.retry.Retry
import io.grpc.Status
import io.grpc.StatusRuntimeException
import org.springframework.stereotype.Component
import java.util.concurrent.TimeUnit

/**
 * Reads permissions from the `PermissionService` of ciba-user-permission-service. Each attempt
 * has a deadline; [retry] wraps [circuitBreaker], so every attempt counts in the circuit breaker.
 * A gRPC error becomes a [PermissionLookupException]: `INVALID_ARGUMENT` an invalid request,
 * `UNAVAILABLE`, `DEADLINE_EXCEEDED` and an open circuit breaker an unreachable service, any other
 * status a failure.
 */
@Component
class PermissionServiceGrpcAdapter(
    private val circuitBreaker: CircuitBreaker,
    private val permissionService: PermissionServiceBlockingStub,
    private val properties: PermissionServiceResilienceProperties,
    private val retry: Retry,
) : LoadPermissionsPort {
    override fun loadPermissions(userId: String): Permissions {
        val call = Retry.decorateSupplier(
            retry,
            CircuitBreaker.decorateSupplier(circuitBreaker) { getPermissions(userId) },
        )
        val response = try {
            call.get()
        } catch (e: StatusRuntimeException) {
            throw PermissionLookupException(e.status.description.orEmpty(), e, reasonOf(e.status.code))
        } catch (e: CallNotPermittedException) {
            throw PermissionLookupException(
                "Circuit breaker of the permission service is open",
                e,
                Reason.UNAVAILABLE,
            )
        }
        return Permissions(response.permissionsList, response.userId)
    }

    private fun getPermissions(userId: String) =
        permissionService
            .withDeadlineAfter(properties.timeout.toMillis(), TimeUnit.MILLISECONDS)
            .getPermissions(getPermissionsRequest { this.userId = userId })

    private fun reasonOf(code: Status.Code): Reason =
        when (code) {
            Status.Code.INVALID_ARGUMENT -> Reason.INVALID_REQUEST
            Status.Code.UNAVAILABLE, Status.Code.DEADLINE_EXCEEDED -> Reason.UNAVAILABLE
            else -> Reason.FAILED
        }
}
