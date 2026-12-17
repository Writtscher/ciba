package de.ciba.security.adapter.inbound.web

import org.springframework.security.oauth2.server.resource.authentication.JwtAuthenticationToken
import org.springframework.web.bind.annotation.GetMapping
import org.springframework.web.bind.annotation.RestController

@RestController
class MeController {
    @GetMapping("/api/me")
    fun me(authentication: JwtAuthenticationToken): MeResponse {
        val jwt = authentication.token
        return MeResponse(
            email = jwt.getClaimAsString("email").orEmpty(),
            firstName = jwt.getClaimAsString("given_name").orEmpty(),
            id = jwt.subject.orEmpty(),
            lastName = jwt.getClaimAsString("family_name").orEmpty(),
            permissions = authentication
                .authorities
                .mapNotNull { it.authority }
                .filterNot { it.startsWith(ROLE_PREFIX) },
            username = jwt.getClaimAsString("preferred_username").orEmpty(),
        )
    }

    private companion object {
        const val ROLE_PREFIX = "ROLE_"
    }
}
