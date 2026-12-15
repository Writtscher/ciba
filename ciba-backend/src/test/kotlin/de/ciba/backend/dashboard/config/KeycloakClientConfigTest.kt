package de.ciba.backend.dashboard.config

import io.kotest.matchers.shouldBe
import org.junit.jupiter.api.Test

class KeycloakClientConfigTest {
    private val properties = KeycloakProperties(
        publicUrl = "http://localhost:8080",
        internalUrl = "http://keycloak:8080",
        realm = "ciba",
        clientId = "ciba-dashboard",
        clientSecret = "secret",
    )
    private val registration = checkNotNull(
        KeycloakClientConfig()
            .clientRegistrationRepository(properties)
            .findByRegistrationId("keycloak"),
    )

    @Test
    fun `browser endpoints use the public url`() {
        // then
        val provider = registration.providerDetails
        provider.authorizationUri shouldBe "http://localhost:8080/realms/ciba/protocol/openid-connect/auth"
        provider.configurationMetadata["end_session_endpoint"] shouldBe
            "http://localhost:8080/realms/ciba/protocol/openid-connect/logout"
        provider.issuerUri shouldBe "http://localhost:8080/realms/ciba"
    }

    @Test
    fun `backchannel endpoints use the internal url`() {
        // then
        val provider = registration.providerDetails
        provider.tokenUri shouldBe "http://keycloak:8080/realms/ciba/protocol/openid-connect/token"
        provider.jwkSetUri shouldBe "http://keycloak:8080/realms/ciba/protocol/openid-connect/certs"
        provider.userInfoEndpoint.uri shouldBe "http://keycloak:8080/realms/ciba/protocol/openid-connect/userinfo"
    }

    @Test
    fun `client is registered with openid scopes`() {
        // then
        registration.clientId shouldBe "ciba-dashboard"
        registration.scopes shouldBe setOf("openid", "profile", "email")
    }
}
