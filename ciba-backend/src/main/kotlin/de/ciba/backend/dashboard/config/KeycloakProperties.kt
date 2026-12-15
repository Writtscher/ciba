package de.ciba.backend.dashboard.config

import org.springframework.boot.context.properties.ConfigurationProperties

/**
 * Keycloak as seen by the browser ([publicUrl]) and by the backend ([internalUrl]); both are the
 * same outside of Docker.
 */
@ConfigurationProperties("ciba.keycloak")
data class KeycloakProperties(
    val publicUrl: String,
    val internalUrl: String,
    val realm: String,
    val clientId: String,
    val clientSecret: String,
)
