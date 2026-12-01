package de.congstar.ciba.ms

import org.springframework.http.MediaType
import org.springframework.security.core.annotation.AuthenticationPrincipal
import org.springframework.security.oauth2.core.oidc.user.OidcUser
import org.springframework.web.bind.annotation.GetMapping
import org.springframework.web.bind.annotation.RestController
import org.springframework.web.util.HtmlUtils

@RestController
class StartPageController {
    @GetMapping("/", produces = [MediaType.TEXT_HTML_VALUE])
    fun startPage(
        @AuthenticationPrincipal user: OidcUser,
    ): String = "<!DOCTYPE html><html><body><p>Angemeldet als ${HtmlUtils.htmlEscape(user.name)}</p></body></html>"
}
