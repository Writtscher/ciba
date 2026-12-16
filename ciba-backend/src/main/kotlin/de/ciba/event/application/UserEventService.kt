package de.ciba.event.application

import de.ciba.event.FindUserEventsUseCase
import de.ciba.event.StoreUserEventUseCase
import de.ciba.event.UserEvent
import de.ciba.event.application.port.outbound.UserEventRepository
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
