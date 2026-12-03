package de.congstar.ciba.keycloak.events

import org.keycloak.events.Event
import org.keycloak.util.JsonSerialization

/** Turns user events into messages on `<prefix>.user.<TYPE>` with a JSON payload. */
class UserEventMessages(
    private val subjectPrefix: String,
) {
    fun from(event: Event): EventMessage =
        EventMessage(
            id = event.id,
            payload = JsonSerialization.writeValueAsBytes(payload(event)),
            subject = "$subjectPrefix.user.${event.type}",
        )

    private companion object {
        fun payload(event: Event): Map<String, Any?> =
            linkedMapOf(
                "id" to event.id,
                "time" to event.time,
                "type" to event.type.name,
                "realmId" to event.realmId,
                "realmName" to event.realmName,
                "clientId" to event.clientId,
                "userId" to event.userId,
                "sessionId" to event.sessionId,
                "ipAddress" to event.ipAddress,
                "error" to event.error,
                "details" to event.details,
            )
    }
}
