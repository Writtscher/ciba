package de.ciba.keycloak.events

class EventMessage(
    val id: String,
    val payload: ByteArray,
    val subject: String,
)
