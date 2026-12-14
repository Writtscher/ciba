package de.ciba.dashboard.config

import org.springframework.boot.context.properties.ConfigurationProperties
import java.time.Duration

@ConfigurationProperties("ciba.permission-service")
data class PermissionServiceProperties(
    val circuitBreaker: CircuitBreakerProperties,
    val retry: RetryProperties,
    val timeout: Duration,
) {
    data class CircuitBreakerProperties(
        val failureRateThreshold: Float,
        val slidingWindowSize: Int,
        val waitDurationInOpenState: Duration,
    )

    data class RetryProperties(
        val initialWait: Duration,
        val maxAttempts: Int,
    )
}
