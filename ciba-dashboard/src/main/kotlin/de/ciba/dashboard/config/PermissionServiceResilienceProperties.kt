package de.ciba.dashboard.config

import org.springframework.boot.context.properties.ConfigurationProperties
import java.time.Duration

@ConfigurationProperties("ciba.permission-service.resilience")
data class PermissionServiceResilienceProperties(
    val circuitBreaker: CircuitBreaker,
    val retry: Retry,
    val timeout: Duration,
) {
    data class CircuitBreaker(
        val failureRateThreshold: Float,
        val slidingWindowSize: Int,
        val waitDurationInOpenState: Duration,
    )

    data class Retry(
        val initialWait: Duration,
        val maxAttempts: Int,
    )
}
