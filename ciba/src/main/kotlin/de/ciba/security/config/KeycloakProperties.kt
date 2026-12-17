package de.ciba.security.config

import org.springframework.boot.context.properties.ConfigurationProperties

/**
 * Keycloak as seen by the browser ([url]) and by the service ([backchannelUrl]); both are the same
 * outside of Docker.
 */
@ConfigurationProperties("ciba.keycloak")
data class KeycloakProperties(
    val backchannelUrl: String,
    val clientId: String,
    val clientSecret: String,
    val realm: String,
    val url: String,
)
