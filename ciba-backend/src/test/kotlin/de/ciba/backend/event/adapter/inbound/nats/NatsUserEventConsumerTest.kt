package de.ciba.backend.event.adapter.inbound.nats

import io.kotest.assertions.throwables.shouldNotThrowAny
import io.kotest.matchers.shouldBe
import io.mockk.mockk
import org.junit.jupiter.api.Test
import java.time.Duration

class NatsUserEventConsumerTest {
    @Test
    fun `retryUntilSetUp retries until the stream exists`() {
        // given
        var attempts = 0
        val waits = mutableListOf<Duration>()

        // when
        val result = retryUntilSetUp(
            retryInterval = Duration.ofSeconds(5),
            isRunning = { true },
            sleep = { waits += it },
        ) {
            attempts++
            if (attempts < 3) throw IllegalStateException("stream not found")
            "consumer"
        }

        // then
        result shouldBe "consumer"
        waits shouldBe listOf(Duration.ofSeconds(5), Duration.ofSeconds(5))
    }

    @Test
    fun `retryUntilSetUp stops when the app stops`() {
        // when
        val result = retryUntilSetUp<String>(Duration.ofSeconds(5), isRunning = { false }, sleep = {}) {
            throw IllegalStateException("stream not found")
        }

        // then
        result shouldBe null
    }

    @Test
    fun `stop does not throw when never started`() {
        // given
        val consumer = NatsUserEventConsumer("nats://localhost:1", "S", "c", mockk())

        // when / then
        shouldNotThrowAny { consumer.stop() }
    }

    @Test
    fun `start with an invalid url does not make stop fail`() {
        // given
        val consumer = NatsUserEventConsumer("::not a url::", "S", "c", mockk())
        consumer.start()

        // when / then
        shouldNotThrowAny { consumer.stop() }
        consumer.isRunning shouldBe false
    }
}
