package de.ciba.dashboard.config

import ciba.permission.v1.PermissionServiceGrpc
import ciba.permission.v1.PermissionServiceGrpc.PermissionServiceBlockingStub
import io.github.resilience4j.circuitbreaker.CircuitBreaker
import io.github.resilience4j.circuitbreaker.CircuitBreakerConfig
import io.github.resilience4j.circuitbreaker.CircuitBreakerRegistry
import io.github.resilience4j.core.IntervalFunction
import io.github.resilience4j.micrometer.tagged.TaggedCircuitBreakerMetrics
import io.github.resilience4j.micrometer.tagged.TaggedRetryMetrics
import io.github.resilience4j.retry.Retry
import io.github.resilience4j.retry.RetryConfig
import io.github.resilience4j.retry.RetryRegistry
import io.grpc.CallOptions
import io.grpc.Channel
import io.grpc.ClientCall
import io.grpc.ClientInterceptor
import io.grpc.MethodDescriptor
import io.grpc.Status
import io.grpc.StatusRuntimeException
import io.micrometer.core.instrument.MeterRegistry
import org.springframework.boot.context.properties.EnableConfigurationProperties
import org.springframework.context.annotation.Bean
import org.springframework.context.annotation.Configuration
import org.springframework.grpc.client.GrpcChannelFactory
import java.time.Duration
import java.util.concurrent.TimeUnit

/**
 * The gRPC client of the permission service and the circuit breaker and retry around it. Every
 * call, each retry included, gets its own deadline of `timeout`. Only
 * `UNAVAILABLE` and `DEADLINE_EXCEEDED` are retried; `INVALID_ARGUMENT` is the caller's fault and
 * does not count against the circuit breaker.
 */
@Configuration(proxyBeanMethods = false)
@EnableConfigurationProperties(PermissionServiceProperties::class)
class PermissionServiceClientConfig {
    @Bean
    fun permissionServiceStub(
        channelFactory: GrpcChannelFactory,
        properties: PermissionServiceProperties,
    ): PermissionServiceBlockingStub =
        PermissionServiceGrpc
            .newBlockingStub(channelFactory.createChannel(CHANNEL))
            .withInterceptors(DeadlineInterceptor(properties.timeout))

    @Bean
    fun permissionServiceCircuitBreaker(
        meterRegistry: MeterRegistry,
        properties: PermissionServiceProperties,
    ): CircuitBreaker {
        val settings = properties.circuitBreaker
        val config = CircuitBreakerConfig
            .custom()
            .failureRateThreshold(settings.failureRateThreshold)
            .slidingWindowSize(settings.slidingWindowSize)
            .minimumNumberOfCalls(settings.slidingWindowSize)
            .waitDurationInOpenState(settings.waitDurationInOpenState)
            .recordException { !hasStatus(it, Status.Code.INVALID_ARGUMENT) }
            .build()
        val registry = CircuitBreakerRegistry.of(config)
        TaggedCircuitBreakerMetrics.ofCircuitBreakerRegistry(registry).bindTo(meterRegistry)
        return registry.circuitBreaker(CHANNEL)
    }

    @Bean
    fun permissionServiceRetry(
        meterRegistry: MeterRegistry,
        properties: PermissionServiceProperties,
    ): Retry {
        val settings = properties.retry
        val config = RetryConfig
            .custom<Any>()
            .maxAttempts(settings.maxAttempts)
            .intervalFunction(IntervalFunction.ofExponentialBackoff(settings.initialWait))
            .retryOnException { hasStatus(it, Status.Code.UNAVAILABLE, Status.Code.DEADLINE_EXCEEDED) }
            .build()
        val registry = RetryRegistry.of(config)
        TaggedRetryMetrics.ofRetryRegistry(registry).bindTo(meterRegistry)
        return registry.retry(CHANNEL)
    }

    private companion object {
        const val CHANNEL = "permission-service"
    }

    private fun hasStatus(
        error: Throwable,
        vararg codes: Status.Code,
    ): Boolean = error is StatusRuntimeException && error.status.code in codes

    /** Sets the deadline per call; `withDeadlineAfter` on the stub would fix one point in time at startup. */
    private class DeadlineInterceptor(
        private val timeout: Duration,
    ) : ClientInterceptor {
        override fun <ReqT, RespT> interceptCall(
            method: MethodDescriptor<ReqT, RespT>,
            callOptions: CallOptions,
            next: Channel,
        ): ClientCall<ReqT, RespT> =
            next.newCall(method, callOptions.withDeadlineAfter(timeout.toMillis(), TimeUnit.MILLISECONDS))
    }
}
