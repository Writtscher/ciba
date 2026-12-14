package de.ciba.dashboard.adapter.outbound.grpc

import ciba.permission.v1.GetPermissionsRequest
import ciba.permission.v1.GetPermissionsResponse
import ciba.permission.v1.PermissionServiceGrpc.PermissionServiceBlockingStub
import ciba.permission.v1.getPermissionsResponse
import de.ciba.dashboard.config.PermissionServiceClientConfig
import de.ciba.dashboard.config.PermissionServiceResilienceProperties
import de.ciba.dashboard.domain.PermissionLookupException
import de.ciba.dashboard.domain.PermissionLookupException.Reason
import de.ciba.dashboard.domain.Permissions
import io.github.resilience4j.circuitbreaker.CallNotPermittedException
import io.grpc.Status
import io.kotest.assertions.throwables.shouldThrow
import io.kotest.matchers.shouldBe
import io.kotest.matchers.types.shouldBeInstanceOf
import io.micrometer.core.instrument.simple.SimpleMeterRegistry
import io.mockk.every
import io.mockk.mockk
import io.mockk.slot
import io.mockk.verify
import org.junit.jupiter.api.BeforeEach
import org.junit.jupiter.api.Test
import org.junit.jupiter.params.ParameterizedTest
import org.junit.jupiter.params.provider.CsvSource
import java.time.Duration
import java.util.concurrent.TimeUnit

class PermissionServiceGrpcAdapterTest {
    private val properties = PermissionServiceResilienceProperties(
        circuitBreaker = PermissionServiceResilienceProperties.CircuitBreaker(
            failureRateThreshold = 50f,
            slidingWindowSize = 10,
            waitDurationInOpenState = Duration.ofSeconds(30),
        ),
        retry = PermissionServiceResilienceProperties.Retry(Duration.ofMillis(1), MAX_ATTEMPTS),
        timeout = Duration.ofSeconds(2),
    )
    private val config = PermissionServiceClientConfig()
    private val circuitBreaker = config.permissionServiceCircuitBreaker(SimpleMeterRegistry(), properties)
    private val permissionService = mockk<PermissionServiceBlockingStub>()
    private val adapter = PermissionServiceGrpcAdapter(
        circuitBreaker,
        permissionService,
        properties,
        config.permissionServiceRetry(SimpleMeterRegistry(), properties),
    )

    @BeforeEach
    fun setUp() {
        every {
            permissionService.withDeadlineAfter(properties.timeout.toMillis(), TimeUnit.MILLISECONDS)
        } returns permissionService
    }

    @Test
    fun `loadPermissions returns the permissions of the user`() {
        // given
        val request = slot<GetPermissionsRequest>()
        every { permissionService.getPermissions(capture(request)) } returns aliceResponse()

        // when
        val permissions = adapter.loadPermissions("alice")

        // then
        permissions shouldBe Permissions(listOf("users:read"), "alice")
        request.captured.userId shouldBe "alice"
        verify { permissionService.withDeadlineAfter(properties.timeout.toMillis(), TimeUnit.MILLISECONDS) }
    }

    @Test
    fun `loadPermissions retries an unavailable permission service`() {
        // given
        every {
            permissionService.getPermissions(any())
        } throws Status.UNAVAILABLE.asRuntimeException() andThen aliceResponse()

        // when
        val permissions = adapter.loadPermissions("alice")

        // then
        permissions shouldBe Permissions(listOf("users:read"), "alice")
        verify(exactly = 2) { permissionService.getPermissions(any()) }
    }

    @ParameterizedTest
    @CsvSource(
        "INVALID_ARGUMENT, INVALID_REQUEST, 1",
        "UNAVAILABLE, UNAVAILABLE, $MAX_ATTEMPTS",
        "DEADLINE_EXCEEDED, UNAVAILABLE, $MAX_ATTEMPTS",
        "INTERNAL, FAILED, 1",
    )
    fun `loadPermissions maps the gRPC status to a lookup error`(
        grpcCode: Status.Code,
        reason: Reason,
        attempts: Int,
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
        verify(exactly = attempts) { permissionService.getPermissions(any()) }
    }

    @Test
    fun `loadPermissions fails without a call while the circuit breaker is open`() {
        // given
        circuitBreaker.transitionToOpenState()

        // when
        val error = shouldThrow<PermissionLookupException> {
            adapter.loadPermissions("alice")
        }

        // then
        error.reason shouldBe Reason.UNAVAILABLE
        error.cause.shouldBeInstanceOf<CallNotPermittedException>()
        verify(exactly = 0) { permissionService.getPermissions(any()) }
    }

    private companion object {
        const val MAX_ATTEMPTS = 3
    }

    private fun aliceResponse(): GetPermissionsResponse =
        getPermissionsResponse {
            userId = "alice"
            permissions += "users:read"
        }
}
