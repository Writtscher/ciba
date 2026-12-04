package de.congstar.ciba.keycloak.events

/** Sends an [EventMessage] without blocking the caller; failures are logged, never thrown. */
fun interface EventPublisher {
    fun publish(message: EventMessage)
}
