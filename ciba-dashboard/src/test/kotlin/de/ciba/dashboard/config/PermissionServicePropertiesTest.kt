package de.ciba.dashboard.config

import io.kotest.matchers.shouldBe
import org.junit.jupiter.api.Test
import org.springframework.boot.context.properties.bind.Binder
import org.springframework.boot.context.properties.source.ConfigurationPropertySources
import org.springframework.boot.env.YamlPropertySourceLoader
import org.springframework.core.io.ClassPathResource
import java.time.Duration

class PermissionServicePropertiesTest {
    @Test
    fun `application yml binds the permission service properties`() {
        // given
        val sources = YamlPropertySourceLoader().load("application", ClassPathResource("application.yml"))
        val binder = Binder(ConfigurationPropertySources.from(sources))

        // when
        val properties = binder
            .bind("ciba.permission-service", PermissionServiceProperties::class.java)
            .get()

        // then
        properties shouldBe PermissionServiceProperties(
            circuitBreaker = PermissionServiceProperties.CircuitBreakerProperties(
                failureRateThreshold = 50f,
                slidingWindowSize = 10,
                waitDurationInOpenState = Duration.ofSeconds(30),
            ),
            retry = PermissionServiceProperties.RetryProperties(Duration.ofMillis(200), 3),
            timeout = Duration.ofSeconds(2),
        )
    }
}
