package de.ciba.security.config

import org.springframework.boot.context.properties.ConfigurationProperties

@ConfigurationProperties("ciba.keycloak")
data class KeycloakProperties(
    val backchannelUrl: String,
    val clientId: String,
    val clientSecret: String,
    val url: String,
)
