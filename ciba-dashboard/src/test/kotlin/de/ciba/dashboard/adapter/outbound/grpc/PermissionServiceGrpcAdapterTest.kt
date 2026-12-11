package de.ciba.dashboard.adapter.outbound.grpc

import ciba.permission.v1.GetPermissionsRequest
import ciba.permission.v1.PermissionServiceGrpc.PermissionServiceBlockingStub
import ciba.permission.v1.getPermissionsResponse
import de.ciba.dashboard.domain.PermissionLookupException
import de.ciba.dashboard.domain.PermissionLookupException.Reason
import de.ciba.dashboard.domain.Permissions
import io.grpc.Status
import io.kotest.assertions.throwables.shouldThrow
import io.kotest.matchers.shouldBe
import io.mockk.every
import io.mockk.mockk
import io.mockk.slot
import org.junit.jupiter.api.Test
import org.junit.jupiter.params.ParameterizedTest
import org.junit.jupiter.params.provider.CsvSource

class PermissionServiceGrpcAdapterTest {
    private val permissionService = mockk<PermissionServiceBlockingStub>()
    private val adapter = PermissionServiceGrpcAdapter(permissionService)

    @Test
    fun `loadPermissions returns the permissions of the user`() {
        // given
        val request = slot<GetPermissionsRequest>()
        every { permissionService.getPermissions(capture(request)) } returns
            getPermissionsResponse {
                userId = "alice"
                permissions += listOf("users:read", "users:write")
            }

        // when
        val permissions = adapter.loadPermissions("alice")

        // then
        permissions shouldBe Permissions(listOf("users:read", "users:write"), "alice")
        request.captured.userId shouldBe "alice"
    }

    @ParameterizedTest
    @CsvSource(
        "INVALID_ARGUMENT, INVALID_REQUEST",
        "UNAVAILABLE, UNAVAILABLE",
        "INTERNAL, FAILED",
        "DEADLINE_EXCEEDED, FAILED",
    )
    fun `loadPermissions maps the gRPC status to a lookup error`(
        grpcCode: Status.Code,
        reason: Reason,
    ) {
        // given
        val grpcError = Status
            .fromCode(grpcCode)
            .withDescription("reason")
            .asRuntimeException()
        every { permissionService.getPermissions(any()) } throws grpcError

        // when
        val error = shouldThrow<PermissionLookupException> {
            adapter.loadPermissions("alice")
        }

        // then
        error.message shouldBe "reason"
        error.reason shouldBe reason
        error.cause shouldBe grpcError
    }
}
