package de.congstar.ciba.keycloak.events

import io.nats.client.JetStream
import io.nats.client.api.PublishAck
import io.nats.client.impl.Headers
import io.nats.client.impl.NatsMessage
import org.jboss.logging.Logger

/**
 * Publishes to JetStream without waiting for the acknowledgement. While NATS is unreachable the
 * client buffers messages until it reconnects; lost messages are only logged, because the events
 * serve audit and monitoring and must never fail a login.
 */
class NatsEventPublisher(
    private val jetStream: JetStream,
) : EventPublisher {
    override fun publish(message: EventMessage) {
        val natsMessage = NatsMessage
            .builder()
            .subject(message.subject)
            .data(message.payload)
            .headers(Headers().add(MSG_ID_HEADER, message.id))
            .build()
        try {
            jetStream.publishAsync(natsMessage).whenComplete { _: PublishAck?, error: Throwable? ->
                // Without an acknowledgement the message may still have been stored, e.g. after a reconnect.
                if (error != null) {
                    log.warnf(error, "Event not acknowledged, id: [%s], subject: [%s]", message.id, message.subject)
                }
            }
        } catch (e: Exception) {
            log.warnf(e, "Event not published, id: [%s], subject: [%s]", message.id, message.subject)
        }
    }

    companion object {
        /** JetStream drops a second message with the same ID within the stream's duplicate window. */
        const val MSG_ID_HEADER = "Nats-Msg-Id"

        private val log: Logger = Logger.getLogger(NatsEventPublisher::class.java)
    }
}
