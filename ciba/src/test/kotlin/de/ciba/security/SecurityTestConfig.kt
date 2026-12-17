package de.ciba.security

import de.ciba.security.application.port.inbound.GetPermissionsUseCase
import de.ciba.security.config.SecurityConfig
import io.mockk.mockk
import org.springframework.boot.test.context.TestConfiguration
import org.springframework.context.annotation.Bean
import org.springframework.context.annotation.Import
import org.springframework.security.oauth2.client.registration.ClientRegistration
import org.springframework.security.oauth2.client.registration.ClientRegistrationRepository
import org.springframework.security.oauth2.client.registration.InMemoryClientRegistrationRepository
import org.springframework.security.oauth2.core.AuthorizationGrantType

/** Security of the app for web tests, with a client registration that needs no Keycloak. */
@TestConfiguration
@Import(SecurityConfig::class)
class SecurityTestConfig {
    @Bean
    fun clientRegistrationRepository(): ClientRegistrationRepository =
        InMemoryClientRegistrationRepository(
            ClientRegistration
                .withRegistrationId("keycloak")
                .clientId("ciba")
                .authorizationGrantType(AuthorizationGrantType.AUTHORIZATION_CODE)
                .redirectUri("{baseUrl}/login/oauth2/code/{registrationId}")
                .authorizationUri("http://keycloak/auth")
                .tokenUri("http://keycloak/token")
                .build(),
        )

    @Bean
    fun getPermissionsUseCase(): GetPermissionsUseCase = mockk()
}
