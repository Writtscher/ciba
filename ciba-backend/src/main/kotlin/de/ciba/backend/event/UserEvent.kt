package de.ciba.backend.event

import java.time.Instant

/** A Keycloak user event; values Keycloak left out are null. */
data class UserEvent(
    val id: String,
    val time: Instant?,
    val type: String,
    val realmId: String?,
    val realmName: String?,
    val clientId: String?,
    val userId: String?,
    val sessionId: String?,
    val ipAddress: String?,
    val error: String?,
    val details: Map<String, String>,
)
