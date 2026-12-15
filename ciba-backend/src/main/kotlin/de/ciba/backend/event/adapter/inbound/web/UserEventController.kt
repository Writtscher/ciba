package de.ciba.backend.event.adapter.inbound.web

import de.ciba.backend.event.FindUserEventsUseCase
import org.springframework.http.HttpStatus
import org.springframework.web.bind.annotation.GetMapping
import org.springframework.web.bind.annotation.RequestParam
import org.springframework.web.bind.annotation.RestController
import org.springframework.web.server.ResponseStatusException

/** Serves the user events of a realm from the last days, newest first, at most 1000. */
@RestController
class UserEventController(
    private val findUserEventsUseCase: FindUserEventsUseCase,
) {
    @GetMapping("/api/events")
    fun events(
        @RequestParam realm: String,
        @RequestParam(defaultValue = "7") days: Int,
    ): List<UserEventResponse> {
        if (realm.isBlank()) {
            throw ResponseStatusException(HttpStatus.BAD_REQUEST, "realm is required")
        }
        if (days !in 1..MAX_DAYS) {
            throw ResponseStatusException(HttpStatus.BAD_REQUEST, "days must be a number between 1 and $MAX_DAYS")
        }
        return findUserEventsUseCase.findUserEvents(realm, days).map(UserEventResponse::of)
    }

    private companion object {
        const val MAX_DAYS = 90
    }
}
