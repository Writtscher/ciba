package de.ciba.backend.event.adapter.inbound.nats

import com.fasterxml.jackson.annotation.JsonIgnoreProperties
import de.ciba.backend.event.UserEvent
import java.time.Instant

/** A Keycloak user event as published by the listener ciba-nats of ciba-keycloak. */
@JsonIgnoreProperties(ignoreUnknown = true)
data class UserEventMessage(
    val id: String,
    val time: Long? = null,
    val type: String,
    val realmId: String? = null,
    val realmName: String? = null,
    val clientId: String? = null,
    val userId: String? = null,
    val sessionId: String? = null,
    val ipAddress: String? = null,
    val error: String? = null,
    val details: Map<String, String>? = null,
) {
    fun toUserEvent() =
        UserEvent(
            id = id,
            time = time?.takeIf { it != 0L }?.let(Instant::ofEpochMilli),
            type = type,
            realmId = realmId?.ifEmpty { null },
            realmName = realmName?.ifEmpty { null },
            clientId = clientId?.ifEmpty { null },
            userId = userId?.ifEmpty { null },
            sessionId = sessionId?.ifEmpty { null },
            ipAddress = ipAddress?.ifEmpty { null },
            error = error?.ifEmpty { null },
            details = details.orEmpty(),
        )
}
