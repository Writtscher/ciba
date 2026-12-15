package de.ciba.backend.dashboard.config

import org.springframework.boot.context.properties.EnableConfigurationProperties
import org.springframework.context.annotation.Bean
import org.springframework.context.annotation.Configuration
import org.springframework.security.oauth2.client.registration.ClientRegistration
import org.springframework.security.oauth2.client.registration.ClientRegistrationRepository
import org.springframework.security.oauth2.client.registration.InMemoryClientRegistrationRepository
import org.springframework.security.oauth2.core.AuthorizationGrantType
import org.springframework.security.oauth2.core.ClientAuthenticationMethod
import org.springframework.security.oauth2.core.oidc.IdTokenClaimNames

/**
 * Registers Keycloak without OIDC discovery, so the browser and the backend can reach it under
 * different URLs. The issuer is set, so Spring still checks the `iss` claim of the ID token.
 */
@Configuration
@EnableConfigurationProperties(KeycloakProperties::class)
class KeycloakClientConfig {
    @Bean
    fun clientRegistrationRepository(properties: KeycloakProperties): ClientRegistrationRepository {
        val publicRealm = "${properties.publicUrl}/realms/${properties.realm}"
        val internalEndpoints = "${properties.internalUrl}/realms/${properties.realm}/protocol/openid-connect"
        val registration = ClientRegistration
            .withRegistrationId(REGISTRATION_ID)
            .clientId(properties.clientId)
            .clientSecret(properties.clientSecret)
            .clientAuthenticationMethod(ClientAuthenticationMethod.CLIENT_SECRET_BASIC)
            .authorizationGrantType(AuthorizationGrantType.AUTHORIZATION_CODE)
            .redirectUri("{baseUrl}/login/oauth2/code/{registrationId}")
            .scope("openid", "profile", "email")
            .issuerUri(publicRealm)
            .authorizationUri("$publicRealm/protocol/openid-connect/auth")
            .tokenUri("$internalEndpoints/token")
            .jwkSetUri("$internalEndpoints/certs")
            .userInfoUri("$internalEndpoints/userinfo")
            .userNameAttributeName(IdTokenClaimNames.SUB)
            .providerConfigurationMetadata(
                mapOf("end_session_endpoint" to "$publicRealm/protocol/openid-connect/logout"),
            ).build()
        return InMemoryClientRegistrationRepository(registration)
    }

    private companion object {
        const val REGISTRATION_ID = "keycloak"
    }
}
