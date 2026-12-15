package de.ciba.backend.event.application

import de.ciba.backend.event.UserEvent
import de.ciba.backend.event.application.port.outbound.UserEventRepository
import io.kotest.matchers.shouldBe
import io.mockk.every
import io.mockk.justRun
import io.mockk.mockk
import io.mockk.verify
import org.junit.jupiter.api.Test
import java.time.Clock
import java.time.Instant
import java.time.ZoneOffset

class UserEventServiceTest {
    private val repository = mockk<UserEventRepository>()
    private val clock = Clock.fixed(Instant.parse("2026-12-15T10:00:00Z"), ZoneOffset.UTC)
    private val service = UserEventService(repository, clock)
    private val event = UserEvent("1", null, "LOGIN", null, "ciba", null, null, null, null, null, emptyMap())

    @Test
    fun `storeUserEvent saves the event`() {
        // given
        justRun { repository.save(event) }

        // when
        service.storeUserEvent(event)

        // then
        verify { repository.save(event) }
    }

    @Test
    fun `findUserEvents searches from the given days back, at most 1000`() {
        // given
        every { repository.findSince("ciba", Instant.parse("2026-12-08T10:00:00Z"), 1000) } returns listOf(event)

        // when
        val found = service.findUserEvents("ciba", 7)

        // then
        found shouldBe listOf(event)
    }
}
