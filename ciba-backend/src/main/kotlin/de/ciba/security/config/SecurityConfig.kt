package de.ciba.security.config

import de.ciba.security.adapter.inbound.jwt.JwtAuthenticationConverter
import de.ciba.security.application.port.inbound.GetPermissionsUseCase
import de.ciba.security.domain.Permission
import org.springframework.context.annotation.Bean
import org.springframework.context.annotation.Configuration
import org.springframework.security.config.annotation.web.builders.HttpSecurity
import org.springframework.security.config.annotation.web.invoke
import org.springframework.security.config.http.SessionCreationPolicy
import org.springframework.security.web.SecurityFilterChain

/**
 * Stateless resource server: every route needs a Keycloak access token as bearer token, except the
 * start page, health and Prometheus; `/api/events` also needs the permission `events:read`.
 * Without a valid token the answer is 401.
 */
@Configuration
class SecurityConfig {
    @Bean
    fun securityFilterChain(
        http: HttpSecurity,
        getPermissionsUseCase: GetPermissionsUseCase,
    ): SecurityFilterChain {
        http {
            authorizeHttpRequests {
                authorize("/", permitAll)
                authorize("/index.html", permitAll)
                authorize("/actuator/health", permitAll)
                authorize("/actuator/health/**", permitAll)
                authorize("/actuator/prometheus", permitAll)
                authorize("/api/events", hasAuthority(Permission.EVENTS_READ))
                authorize(anyRequest, authenticated)
            }
            oauth2ResourceServer {
                jwt {
                    jwtAuthenticationConverter = JwtAuthenticationConverter(getPermissionsUseCase)
                }
            }
            sessionManagement {
                sessionCreationPolicy = SessionCreationPolicy.STATELESS
            }
            csrf { disable() }
        }

        return http.build()
    }
}
