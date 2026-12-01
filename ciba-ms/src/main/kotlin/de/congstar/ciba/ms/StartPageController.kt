package de.congstar.ciba.ms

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
        return "index"
    }
}
