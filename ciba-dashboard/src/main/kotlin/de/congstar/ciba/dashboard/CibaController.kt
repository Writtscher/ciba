package de.congstar.ciba.dashboard

import org.springframework.security.oauth2.client.OAuth2AuthorizedClient
import org.springframework.security.oauth2.client.annotation.RegisteredOAuth2AuthorizedClient
import org.springframework.stereotype.Controller
import org.springframework.web.bind.annotation.GetMapping
import org.springframework.web.bind.annotation.PathVariable
import org.springframework.web.bind.annotation.PostMapping
import org.springframework.web.bind.annotation.ResponseBody

/** Page on which the customer approves or denies an agent's request to log in as the customer. */
@Controller
class CibaController(
    private val cibaRequestClient: CibaRequestClient,
) {
    @GetMapping("/ciba")
    fun cibaPage(): String = "ciba"

    @GetMapping("/ciba/requests")
    @ResponseBody
    fun pendingRequests(
        @RegisteredOAuth2AuthorizedClient("ciba") client: OAuth2AuthorizedClient,
    ): List<CibaRequest> = cibaRequestClient.pendingRequests(client.accessToken)

    @PostMapping("/ciba/requests/{id}/approve")
    fun approve(
        @RegisteredOAuth2AuthorizedClient("ciba") client: OAuth2AuthorizedClient,
        @PathVariable id: String,
    ): String {
        cibaRequestClient.approve(client.accessToken, id)
        return "redirect:/ciba"
    }

    @PostMapping("/ciba/requests/{id}/deny")
    fun deny(
        @RegisteredOAuth2AuthorizedClient("ciba") client: OAuth2AuthorizedClient,
        @PathVariable id: String,
    ): String {
        cibaRequestClient.deny(client.accessToken, id)
        return "redirect:/ciba"
    }
}
