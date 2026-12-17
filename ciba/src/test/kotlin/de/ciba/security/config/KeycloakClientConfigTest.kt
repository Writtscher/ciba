package de.ciba.security.config

import io.kotest.matchers.shouldBe
import org.junit.jupiter.api.Test

class KeycloakClientConfigTest {
    private val properties = KeycloakProperties(
        backchannelUrl = "http://keycloak:8080",
        clientId = "ciba",
        clientSecret = "secret",
        realm = "ciba",
        url = "http://localhost:8080",
    )

    @Test
    fun `clientRegistrationRepository uses the public url for browser endpoints`() {
        // when
        val provider = registration().providerDetails

        // then
        provider.authorizationUri shouldBe "http://localhost:8080/realms/ciba/protocol/openid-connect/auth"
        provider.configurationMetadata["end_session_endpoint"] shouldBe
            "http://localhost:8080/realms/ciba/protocol/openid-connect/logout"
        provider.issuerUri shouldBe "http://localhost:8080/realms/ciba"
    }

    @Test
    fun `clientRegistrationRepository uses the backchannel url for backchannel endpoints`() {
        // when
        val provider = registration().providerDetails

        // then
        provider.tokenUri shouldBe "http://keycloak:8080/realms/ciba/protocol/openid-connect/token"
        provider.jwkSetUri shouldBe "http://keycloak:8080/realms/ciba/protocol/openid-connect/certs"
        provider.userInfoEndpoint.uri shouldBe "http://keycloak:8080/realms/ciba/protocol/openid-connect/userinfo"
    }

    @Test
    fun `clientRegistrationRepository registers the client with openid scopes`() {
        // when
        val registration = registration()

        // then
        registration.clientId shouldBe "ciba"
        registration.scopes shouldBe setOf("openid", "profile", "email")
    }

    private fun registration() =
        checkNotNull(
            KeycloakClientConfig()
                .clientRegistrationRepository(properties)
                .findByRegistrationId("keycloak"),
        )
}
