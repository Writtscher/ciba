package de.ciba.backend.event.application

import de.ciba.backend.event.FindUserEventsUseCase
import de.ciba.backend.event.StoreUserEventUseCase
import de.ciba.backend.event.UserEvent
import de.ciba.backend.event.application.port.outbound.UserEventRepository
import org.springframework.stereotype.Service
import java.time.Clock
import java.time.Duration

@Service
class UserEventService(
    private val repository: UserEventRepository,
    private val clock: Clock,
) : StoreUserEventUseCase,
    FindUserEventsUseCase {
    override fun storeUserEvent(event: UserEvent) = repository.save(event)

    override fun findUserEvents(realm: String, days: Int): List<UserEvent> =
        repository.findSince(realm, clock.instant().minus(Duration.ofDays(days.toLong())), MAX_FOUND_EVENTS)

    private companion object {
        const val MAX_FOUND_EVENTS = 1000
    }
}
