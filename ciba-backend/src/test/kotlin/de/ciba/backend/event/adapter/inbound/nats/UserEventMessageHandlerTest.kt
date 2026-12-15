package de.ciba.backend.event.adapter.inbound.nats

import de.ciba.backend.event.StoreUserEventUseCase
import de.ciba.backend.event.UserEvent
import io.kotest.matchers.shouldBe
import io.mockk.every
import io.mockk.just
import io.mockk.mockk
import io.mockk.Runs
import io.mockk.slot
import io.mockk.verify
import io.nats.client.Message
import org.junit.jupiter.api.BeforeEach
import org.junit.jupiter.api.Test
import tools.jackson.databind.json.JsonMapper
import tools.jackson.module.kotlin.kotlinModule
import java.time.Duration
import java.time.Instant

class UserEventMessageHandlerTest {
    private val message = mockk<Message>()
    private val storeUserEventUseCase = mockk<StoreUserEventUseCase>()
    private val jsonMapper = JsonMapper.builder().addModule(kotlinModule()).build()
    private val handler = UserEventMessageHandler(jsonMapper, storeUserEventUseCase)

    @BeforeEach
    fun setUp() {
        every { message.subject } returns "keycloak.event.user.LOGIN"
        every { message.ack() } just Runs
        every { message.term() } just Runs
        every { message.nakWithDelay(any<Duration>()) } just Runs
    }

    @Test
    fun `handle stores and acknowledges a user event`() {
        // given
        every {
            message.data
        } returns """
            {"id":"1","time":1764750600000,"type":"LOGIN","realmName":"ciba","clientId":"ciba-dashboard",
             "userId":"u","details":{"username":"max"}}
        """.toByteArray()
        val stored = slot<UserEvent>()
        every { storeUserEventUseCase.storeUserEvent(capture(stored)) } just Runs

        // when
        handler.handle(message)

        // then
        stored.captured shouldBe UserEvent(
            "1", Instant.ofEpochMilli(1764750600000), "LOGIN", null, "ciba", "ciba-dashboard",
            "u", null, null, null, mapOf("username" to "max"),
        )
        verify { message.ack() }
    }

    @Test
    fun `handle accepts unknown and missing fields`() {
        // given
        every { message.data } returns """{"id":"1","type":"LOGIN","unknown":true,"realmId":""}""".toByteArray()
        val stored = slot<UserEvent>()
        every { storeUserEventUseCase.storeUserEvent(capture(stored)) } just Runs

        // when
        handler.handle(message)

        // then
        stored.captured shouldBe UserEvent("1", null, "LOGIN", null, null, null, null, null, null, null, emptyMap())
        verify { message.ack() }
    }

    @Test
    fun `handle terminates an unreadable message`() {
        // given
        every { message.data } returns "not json".toByteArray()

        // when
        handler.handle(message)

        // then
        verify { message.term() }
        verify(exactly = 0) { storeUserEventUseCase.storeUserEvent(any()) }
    }

    @Test
    fun `handle terminates a message without id or type`() {
        // given
        every { message.data } returns """{"time":1}""".toByteArray()

        // when
        handler.handle(message)

        // then
        verify { message.term() }
    }

    @Test
    fun `handle redelivers a failed store after 5 seconds`() {
        // given
        every { message.data } returns """{"id":"1","type":"LOGIN"}""".toByteArray()
        every { storeUserEventUseCase.storeUserEvent(any()) } throws RuntimeException("db down")

        // when
        handler.handle(message)

        // then
        verify { message.nakWithDelay(Duration.ofSeconds(5)) }
        verify(exactly = 0) { message.ack() }
    }
}
