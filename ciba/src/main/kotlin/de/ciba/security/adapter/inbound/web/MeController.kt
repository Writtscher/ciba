package de.ciba.security.adapter.inbound.web

import org.springframework.security.core.annotation.AuthenticationPrincipal
import org.springframework.security.oauth2.core.oidc.user.OidcUser
import org.springframework.web.bind.annotation.GetMapping
import org.springframework.web.bind.annotation.RestController

/** Returns the logged-in user from the session, with the permissions loaded at login. */
@RestController
class MeController {
    @GetMapping("/api/me")
    fun me(
        @AuthenticationPrincipal user: OidcUser,
    ): MeResponse =
        MeResponse(
            email = user.email.orEmpty(),
            firstName = user.givenName.orEmpty(),
            id = user.subject.orEmpty(),
            lastName = user.familyName.orEmpty(),
            permissions = user
                .authorities
                .mapNotNull { it.authority }
                .filterNot { it.startsWith(ROLE_PREFIX) },
            username = user.preferredUsername.orEmpty(),
        )

    private companion object {
        const val ROLE_PREFIX = "ROLE_"
    }
}
