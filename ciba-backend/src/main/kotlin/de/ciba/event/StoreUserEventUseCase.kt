package de.ciba.event

interface StoreUserEventUseCase {
    /** Stores [event]; storing an event with the same id again leaves it unchanged. */
    fun storeUserEvent(event: UserEvent)
}
