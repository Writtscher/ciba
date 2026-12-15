package de.ciba.backend.event.application.port.outbound

import de.ciba.backend.event.UserEvent
import java.time.Instant

interface UserEventRepository {
    fun save(event: UserEvent)

    fun findSince(realm: String, since: Instant, limit: Int): List<UserEvent>
}
