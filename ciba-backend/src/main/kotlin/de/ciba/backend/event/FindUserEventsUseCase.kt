package de.ciba.backend.event

interface FindUserEventsUseCase {
    /** Returns the events of [realm] from the last [days] by event time, newest first, at most 1000. */
    fun findUserEvents(realm: String, days: Int): List<UserEvent>
}
