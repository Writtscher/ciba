package de.ciba.backend.event.adapter.inbound.nats

import de.ciba.backend.event.StoreUserEventUseCase
import io.github.oshai.kotlinlogging.KotlinLogging
import io.nats.client.Message
import tools.jackson.core.JacksonException
import tools.jackson.databind.json.JsonMapper
import tools.jackson.module.kotlin.readValue
import java.time.Duration

/**
 * Stores a user event and acknowledges it. An event that cannot be stored is redelivered after
 * [REDELIVERY_DELAY]; a message that is no user event is terminated, so it is not delivered again.
 */
class UserEventMessageHandler(
    private val jsonMapper: JsonMapper,
    private val storeUserEventUseCase: StoreUserEventUseCase,
) {
    fun handle(message: Message) {
        val event = try {
            jsonMapper.readValue<UserEventMessage>(message.data).toUserEvent()
        } catch (e: JacksonException) {
            log.warn(e) { "User event on [${message.subject}] not readable, dropped" }
            message.term()
            return
        }
        try {
            storeUserEventUseCase.storeUserEvent(event)
        } catch (e: RuntimeException) {
            log.warn(e) { "User event [${event.id}] not stored, redelivering in [$REDELIVERY_DELAY]" }
            message.nakWithDelay(REDELIVERY_DELAY)
            return
        }
        log.info { "User event [${event.id}] of type [${event.type}] in realm [${event.realmName}] stored" }
        message.ack()
    }

    private companion object {
        val REDELIVERY_DELAY: Duration = Duration.ofSeconds(5)
        val log = KotlinLogging.logger {}
    }
}
