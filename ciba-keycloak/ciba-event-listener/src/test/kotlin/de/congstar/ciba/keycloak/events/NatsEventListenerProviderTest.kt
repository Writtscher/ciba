package de.congstar.ciba.keycloak.events

import io.kotest.matchers.shouldBe
import io.mockk.every
import io.mockk.just
import io.mockk.mockk
import io.mockk.Runs
import io.mockk.slot
import io.mockk.verify
import org.junit.jupiter.api.BeforeEach
import org.junit.jupiter.api.Test
import org.keycloak.events.Event
import org.keycloak.events.EventType
import org.keycloak.events.admin.AdminEvent
import org.keycloak.models.KeycloakTransaction
import org.keycloak.models.KeycloakTransactionManager

class NatsEventListenerProviderTest {

    private val publisher = mockk<EventPublisher>()
    private val transactionManager = mockk<KeycloakTransactionManager>()
    private val transaction = slot<KeycloakTransaction>()
    private val provider = NatsEventListenerProvider(
        UserEventMessages("keycloak.event"),
        publisher,
        transactionManager,
    )
    private val event = Event().apply {
        id = "event-1"
        type = EventType.LOGIN
        realmName = "ciba"
    }

    @BeforeEach
    fun setUp() {
        every { transactionManager.enlistAfterCompletion(capture(transaction)) } just Runs
        every { publisher.publish(any()) } just Runs
    }

    @Test
    fun `onEvent publishes the event after commit`() {
        // given
        val message = slot<EventMessage>()
        every { publisher.publish(capture(message)) } just Runs

        // when
        provider.onEvent(event)

        // then
        verify(exactly = 0) { publisher.publish(any()) }
        transaction.captured.begin()
        transaction.captured.commit()
        message.captured.id shouldBe "event-1"
        message.captured.subject shouldBe "keycloak.event.user.ciba.LOGIN"
    }

    @Test
    fun `onEvent publishes nothing after rollback`() {
        // when
        provider.onEvent(event)

        // then
        transaction.captured.begin()
        transaction.captured.rollback()
        verify(exactly = 0) { publisher.publish(any()) }
    }

    @Test
    fun `onEvent ignores admin events`() {
        // when
        provider.onEvent(AdminEvent(), true)

        // then
        verify(exactly = 0) {
            transactionManager.enlistAfterCompletion(any())
            publisher.publish(any())
        }
    }
}
