package de.congstar.ciba.keycloak.example

import org.jboss.logging.Logger
import org.keycloak.events.Event
import org.keycloak.events.EventListenerProvider
import org.keycloak.events.admin.AdminEvent

class ExampleEventListenerProvider : EventListenerProvider {

    override fun onEvent(event: Event) {
        LOG.infof("Event %s for user %s in realm %s", event.type, event.userId, event.realmId)
    }

    override fun onEvent(event: AdminEvent, includeRepresentation: Boolean) {
        LOG.infof("Admin event %s on %s", event.operationType, event.resourcePath)
    }

    override fun close() = Unit

    private companion object {
        val LOG: Logger = Logger.getLogger(ExampleEventListenerProvider::class.java)
    }
}
