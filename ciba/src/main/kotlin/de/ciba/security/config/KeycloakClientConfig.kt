package de.ciba.security.config

import org.springframework.boot.context.properties.EnableConfigurationProperties
import org.springframework.context.annotation.Bean
import org.springframework.context.annotation.Configuration
import org.springframework.security.oauth2.client.registration.ClientRegistration
import org.springframework.security.oauth2.client.registration.ClientRegistrationRepository
import org.springframework.security.oauth2.client.registration.InMemoryClientRegistrationRepository
import org.springframework.security.oauth2.core.AuthorizationGrantType
import org.springframework.security.oauth2.core.ClientAuthenticationMethod
import org.springframework.security.oauth2.core.oidc.IdTokenClaimNames

@Configuration
@EnableConfigurationProperties(KeycloakProperties::class)
class KeycloakClientConfig {
    @Bean
    fun clientRegistrationRepository(properties: KeycloakProperties): ClientRegistrationRepository {
        val realm = "${properties.url}/realms/$REALM"
        val backchannelEndpoints = "${properties.backchannelUrl}/realms/$REALM/protocol/openid-connect"

        val registration = ClientRegistration
            .withRegistrationId(REGISTRATION_ID)
            .clientId(properties.clientId)
            .clientSecret(properties.clientSecret)
            .clientAuthenticationMethod(ClientAuthenticationMethod.CLIENT_SECRET_BASIC)
            .authorizationGrantType(AuthorizationGrantType.AUTHORIZATION_CODE)
            .redirectUri("{baseUrl}/login/oauth2/code/{registrationId}")
            .scope("openid", "profile", "email")
            .issuerUri(realm)
            .authorizationUri("$realm/protocol/openid-connect/auth")
            .tokenUri("$backchannelEndpoints/token")
            .jwkSetUri("$backchannelEndpoints/certs")
            .userInfoUri("$backchannelEndpoints/userinfo")
            .userNameAttributeName(IdTokenClaimNames.SUB)
            .providerConfigurationMetadata(mapOf("end_session_endpoint" to "$realm/protocol/openid-connect/logout"))
            .build()

        return InMemoryClientRegistrationRepository(registration)
    }

    private companion object {
        const val REALM = "ciba"
        const val REGISTRATION_ID = "keycloak"
    }
}
