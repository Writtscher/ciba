package de.congstar.ciba.keycloak.events

import io.kotest.matchers.shouldBe
import org.junit.jupiter.api.Test
import org.keycloak.events.Event
import org.keycloak.events.EventType
import org.keycloak.util.JsonSerialization

class UserEventMessagesTest {

    private val messages = UserEventMessages("keycloak.event")

    @Test
    fun `from builds subject, id and JSON payload`() {
        // given
        val event = Event().apply {
            id = "event-1"
            time = 1_700_000_000_000
            type = EventType.LOGIN_ERROR
            realmId = "realm-id"
            realmName = "ciba"
            clientId = "account"
            userId = "user-1"
            sessionId = "session-1"
            ipAddress = "10.0.0.1"
            error = "invalid_user_credentials"
            details = mapOf("username" to "max")
        }

        // when
        val message = messages.from(event)

        // then
        message.id shouldBe "event-1"
        message.subject shouldBe "keycloak.event.user.LOGIN_ERROR"
        JsonSerialization.readValue(message.payload, Map::class.java) shouldBe mapOf(
            "id" to "event-1",
            "time" to 1_700_000_000_000,
            "type" to "LOGIN_ERROR",
            "realmId" to "realm-id",
            "realmName" to "ciba",
            "clientId" to "account",
            "userId" to "user-1",
            "sessionId" to "session-1",
            "ipAddress" to "10.0.0.1",
            "error" to "invalid_user_credentials",
            "details" to mapOf("username" to "max"),
        )
    }
}
