package de.ciba.security.config

import de.ciba.security.adapter.inbound.oidc.PermissionOidcUserService
import de.ciba.security.application.port.inbound.GetPermissionsUseCase
import de.ciba.security.domain.Permission
import org.springframework.context.annotation.Bean
import org.springframework.context.annotation.Configuration
import org.springframework.http.HttpStatus
import org.springframework.security.config.annotation.web.builders.HttpSecurity
import org.springframework.security.config.annotation.web.invoke
import org.springframework.security.oauth2.client.oidc.userinfo.OidcUserService
import org.springframework.security.oauth2.client.oidc.web.logout.OidcClientInitiatedLogoutSuccessHandler
import org.springframework.security.oauth2.client.registration.ClientRegistrationRepository
import org.springframework.security.web.SecurityFilterChain
import org.springframework.security.web.authentication.HttpStatusEntryPoint
import org.springframework.security.web.servlet.util.matcher.PathPatternRequestMatcher

/**
 * Every route needs a Keycloak login (authorization code flow), except health and Prometheus;
 * `/api/events` also needs the permission `events:read`. Unauthenticated calls to `/api/` get 401
 * instead of a redirect, so the SPA can react. Logout ends the session and the Keycloak session.
 */
@Configuration
class SecurityConfig {
    @Bean
    fun securityFilterChain(
        http: HttpSecurity,
        clientRegistrationRepository: ClientRegistrationRepository,
        getPermissionsUseCase: GetPermissionsUseCase,
    ): SecurityFilterChain {
        http.csrf { csrf -> csrf.spa() }

        http {
            authorizeHttpRequests {
                authorize("/actuator/health", permitAll)
                authorize("/actuator/health/**", permitAll)
                authorize("/actuator/prometheus", permitAll)
                authorize("/api/events", hasAuthority(Permission.EVENTS_READ))
                authorize(anyRequest, authenticated)
            }
            oauth2Login {
                userInfoEndpoint {
                    oidcUserService = PermissionOidcUserService(OidcUserService(), getPermissionsUseCase)
                }
            }
            logout {
                logoutSuccessHandler = OidcClientInitiatedLogoutSuccessHandler(clientRegistrationRepository)
                    .apply { setPostLogoutRedirectUri("{baseUrl}") }
            }
            exceptionHandling {
                defaultAuthenticationEntryPointFor(
                    HttpStatusEntryPoint(HttpStatus.UNAUTHORIZED),
                    PathPatternRequestMatcher.withDefaults().matcher("/api/**"),
                )
            }
        }

        return http.build()
    }
}
