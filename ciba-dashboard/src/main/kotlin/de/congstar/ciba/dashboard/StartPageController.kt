package de.congstar.ciba.dashboard

import org.springframework.security.core.annotation.AuthenticationPrincipal
import org.springframework.security.oauth2.core.oidc.user.OidcUser
import org.springframework.stereotype.Controller
import org.springframework.ui.Model
import org.springframework.web.bind.annotation.GetMapping

@Controller
class StartPageController {
    @GetMapping("/")
    fun startPage(
        @AuthenticationPrincipal user: OidcUser,
        model: Model,
    ): String {
        model.addAttribute("username", user.name)
        model.addAttribute("agentUsername", agentUsername(user))
        return "index"
    }

    /** The agent from the actor claim `act`, or null if the user logged in themselves. */
    private fun agentUsername(user: OidcUser): String? =
        user
            .getClaimAsMap(ACTOR_CLAIM)
            ?.get("preferred_username")
            ?.toString()

    private companion object {
        const val ACTOR_CLAIM = "act"
    }
}
