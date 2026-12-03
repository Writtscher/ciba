package de.congstar.ciba.keycloak.events

import io.kotest.assertions.throwables.shouldNotThrowAny
import io.kotest.matchers.shouldBe
import io.mockk.every
import io.mockk.mockk
import io.mockk.slot
import io.nats.client.JetStream
import io.nats.client.Message
import io.nats.client.api.PublishAck
import org.junit.jupiter.api.Test
import java.util.concurrent.CompletableFuture

class NatsEventPublisherTest {

    private val jetStream = mockk<JetStream>()
    private val publisher = NatsEventPublisher(jetStream)
    private val message = EventMessage(
        id = "event-1",
        payload = "{}".toByteArray(),
        subject = "keycloak.event.user.ciba.LOGIN",
    )

    @Test
    fun `publish sends subject, payload and message ID header`() {
        // given
        val natsMessage = slot<Message>()
        every { jetStream.publishAsync(capture(natsMessage)) } returns CompletableFuture<PublishAck>()

        // when
        publisher.publish(message)

        // then
        with(natsMessage.captured) {
            subject shouldBe "keycloak.event.user.ciba.LOGIN"
            String(data) shouldBe "{}"
            headers.getFirst(NatsEventPublisher.MSG_ID_HEADER) shouldBe "event-1"
        }
    }

    @Test
    fun `publish does not throw when publishing fails at once`() {
        // given
        every { jetStream.publishAsync(any<Message>()) } throws IllegalStateException("Connection closed")

        // when / then
        shouldNotThrowAny { publisher.publish(message) }
    }

    @Test
    fun `publish does not throw when the acknowledgement fails`() {
        // given
        every {
            jetStream.publishAsync(any<Message>())
        } returns CompletableFuture.failedFuture(IllegalStateException("Timeout"))

        // when / then
        shouldNotThrowAny { publisher.publish(message) }
    }
}
