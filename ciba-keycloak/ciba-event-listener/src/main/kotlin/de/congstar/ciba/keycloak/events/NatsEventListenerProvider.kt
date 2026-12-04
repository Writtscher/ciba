package de.congstar.ciba.keycloak.events

import org.keycloak.events.Event
import org.keycloak.events.EventListenerProvider
import org.keycloak.events.admin.AdminEvent
import org.keycloak.models.AbstractKeycloakTransaction
import org.keycloak.models.KeycloakTransactionManager

/**
 * Publishes user events once the Keycloak transaction has committed, so events of rolled back
 * requests never reach NATS. Admin events are not published yet.
 */
class NatsEventListenerProvider(
    private val messages: UserEventMessages,
    private val publisher: EventPublisher,
    private val transactionManager: KeycloakTransactionManager,
) : EventListenerProvider {
    override fun onEvent(event: Event) {
        // Build the message now: Keycloak may reuse the event object after this call.
        val message = messages.from(event)
        transactionManager.enlistAfterCompletion(
            object : AbstractKeycloakTransaction() {
                override fun commitImpl() = publisher.publish(message)

                override fun rollbackImpl() = Unit
            },
        )
    }

    override fun onEvent(event: AdminEvent, includeRepresentation: Boolean) = Unit

    override fun close() = Unit
}
