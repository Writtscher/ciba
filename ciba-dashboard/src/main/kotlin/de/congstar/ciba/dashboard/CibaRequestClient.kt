package de.congstar.ciba.dashboard

import org.springframework.beans.factory.annotation.Value
import org.springframework.core.ParameterizedTypeReference
import org.springframework.security.oauth2.core.OAuth2AccessToken
import org.springframework.stereotype.Component
import org.springframework.web.client.RestClient

/** Calls the CIBA request API of the Keycloak realm with the access token of the logged-in customer. */
@Component
class CibaRequestClient(
    restClientBuilder: RestClient.Builder,
    @Value("\${spring.security.oauth2.client.provider.ciba.issuer-uri}") issuerUri: String,
) {
    private val restClient = restClientBuilder.baseUrl("$issuerUri/ciba/requests").build()

    fun pendingRequests(accessToken: OAuth2AccessToken): List<CibaRequest> =
        restClient
            .get()
            .headers { it.setBearerAuth(accessToken.tokenValue) }
            .retrieve()
            .body(object : ParameterizedTypeReference<List<CibaRequest>>() {})
            .orEmpty()

    fun approve(
        accessToken: OAuth2AccessToken,
        id: String,
    ) = decide(accessToken, id, "approve")

    fun deny(
        accessToken: OAuth2AccessToken,
        id: String,
    ) = decide(accessToken, id, "deny")

    private fun decide(
        accessToken: OAuth2AccessToken,
        id: String,
        decision: String,
    ) {
        restClient
            .post()
            .uri("/{id}/{decision}", id, decision)
            .headers { it.setBearerAuth(accessToken.tokenValue) }
            .retrieve()
            .toBodilessEntity()
    }
}

data class CibaRequest(
    val id: String,
    val agentUsername: String,
    val createdAt: Long,
    val expiresAt: Long,
)
