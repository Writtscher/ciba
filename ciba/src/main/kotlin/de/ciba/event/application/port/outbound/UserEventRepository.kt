package de.ciba.event.application.port.outbound

import de.ciba.event.UserEvent
import java.time.Instant

interface UserEventRepository {
    fun save(event: UserEvent)

    fun findSince(realm: String, since: Instant, limit: Int): List<UserEvent>
}
