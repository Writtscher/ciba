package de.ciba.backend.event.adapter.inbound.web

import com.fasterxml.jackson.annotation.JsonInclude
import de.ciba.backend.event.UserEvent
import java.time.Instant

/** A user event in the HTTP API; empty fields are left out. */
@JsonInclude(JsonInclude.Include.NON_EMPTY)
data class UserEventResponse(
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
) {
    companion object {
        fun of(event: UserEvent) =
            UserEventResponse(
                event.id, event.time, event.type, event.realmId, event.realmName, event.clientId,
                event.userId, event.sessionId, event.ipAddress, event.error, event.details,
            )
    }
}
