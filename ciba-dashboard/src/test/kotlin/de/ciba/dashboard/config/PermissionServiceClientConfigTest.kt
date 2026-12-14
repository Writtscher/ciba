package de.ciba.dashboard.config

import ciba.permission.v1.getPermissionsRequest
import io.grpc.CallOptions
import io.grpc.ManagedChannel
import io.kotest.assertions.throwables.shouldThrow
import io.kotest.matchers.collections.shouldHaveSize
import io.kotest.matchers.longs.shouldBeBetween
import io.mockk.every
import io.mockk.mockk
import org.junit.jupiter.api.Test
import org.springframework.grpc.client.GrpcChannelFactory
import java.time.Duration
import java.util.concurrent.TimeUnit

class PermissionServiceClientConfigTest {
    private val channel = mockk<ManagedChannel>()
    private val channelFactory = mockk<GrpcChannelFactory>()
    private val properties = PermissionServiceProperties(
        circuitBreaker = PermissionServiceProperties.CircuitBreakerProperties(
            failureRateThreshold = 50f,
            slidingWindowSize = 10,
            waitDurationInOpenState = Duration.ofSeconds(30),
        ),
        retry = PermissionServiceProperties.RetryProperties(Duration.ofMillis(200), 3),
        timeout = Duration.ofSeconds(2),
    )

    @Test
    fun `permissionServiceStub sets the deadline per call, not at creation`() {
        // given
        val callOptions = mutableListOf<CallOptions>()
        every { channelFactory.createChannel("permission-service") } returns channel
        every { channel.newCall<Any, Any>(any(), capture(callOptions)) } throws StopCall()
        val stub = PermissionServiceClientConfig().permissionServiceStub(channelFactory, properties)
        Thread.sleep(PAUSE_MILLIS)

        // when
        repeat(2) {
            shouldThrow<StopCall> { stub.getPermissions(getPermissionsRequest { userId = "alice" }) }
        }

        // then
        val timeout = properties.timeout.toMillis()
        callOptions.map { it.deadline?.timeRemaining(TimeUnit.MILLISECONDS) } shouldHaveSize 2
        callOptions.forEach {
            it.deadline!!.timeRemaining(TimeUnit.MILLISECONDS).shouldBeBetween(timeout - TOLERANCE_MILLIS, timeout)
        }
    }

    private companion object {
        /** A deadline fixed when the stub is created would have lost this pause. */
        const val PAUSE_MILLIS = 500L
        const val TOLERANCE_MILLIS = 200L
    }

    private class StopCall : RuntimeException()
}
