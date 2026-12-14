package de.ciba.dashboard.config

import de.ciba.dashboard.adapter.inbound.security.PermissionOidcUserService
import de.ciba.dashboard.application.port.inbound.GetPermissionsUseCase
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
import org.springframework.security.web.csrf.CookieCsrfTokenRepository
import org.springframework.security.web.servlet.util.matcher.PathPatternRequestMatcher

/**
 * Every route needs a Keycloak login, except health and Prometheus. Unauthenticated calls to
 * `/api/` get 401 instead of a redirect, so the SPA can react. Logout ends the session and the
 * Keycloak session.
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
