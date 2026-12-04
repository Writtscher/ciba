package de.congstar.ciba.dashboard

import org.springframework.boot.test.context.TestConfiguration
import org.springframework.context.annotation.Bean
import org.springframework.security.oauth2.client.registration.ClientRegistration
import org.springframework.security.oauth2.client.registration.ClientRegistrationRepository
import org.springframework.security.oauth2.client.registration.InMemoryClientRegistrationRepository
import org.springframework.security.oauth2.core.AuthorizationGrantType

/** Client registration `ciba` without the issuer lookup, so the tests need no Keycloak. */
@TestConfiguration
class TestClientRegistrationConfiguration {
    @Bean
    fun clientRegistrationRepository(): ClientRegistrationRepository = InMemoryClientRegistrationRepository(CIBA_REGISTRATION)

    companion object {
        val CIBA_REGISTRATION: ClientRegistration =
            ClientRegistration
                .withRegistrationId("ciba")
                .clientId("ciba")
                .clientSecret("a-secret")
                .authorizationGrantType(AuthorizationGrantType.AUTHORIZATION_CODE)
                .redirectUri("{baseUrl}/login/oauth2/code/{registrationId}")
                .authorizationUri("http://keycloak/auth")
                .tokenUri("http://keycloak/token")
                .providerConfigurationMetadata(mapOf("end_session_endpoint" to "http://keycloak/logout"))
                .build()
    }
}
