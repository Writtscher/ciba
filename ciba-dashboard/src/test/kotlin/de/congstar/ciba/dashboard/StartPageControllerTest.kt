package de.congstar.ciba.dashboard

import io.kotest.matchers.string.shouldContain
import io.kotest.matchers.string.shouldNotContain
import org.hamcrest.Matchers.containsString
import org.junit.jupiter.api.Test
import org.springframework.beans.factory.annotation.Autowired
import org.springframework.boot.webmvc.test.autoconfigure.WebMvcTest
import org.springframework.context.annotation.Import
import org.springframework.security.core.authority.SimpleGrantedAuthority
import org.springframework.security.oauth2.core.oidc.OidcIdToken
import org.springframework.security.oauth2.core.oidc.user.DefaultOidcUser
import org.springframework.security.test.web.servlet.request.SecurityMockMvcRequestPostProcessors.oidcLogin
import org.springframework.test.web.servlet.MockMvc
import org.springframework.test.web.servlet.get
import org.springframework.test.web.servlet.post
import org.springframework.security.test.web.servlet.request.SecurityMockMvcRequestPostProcessors.csrf

@WebMvcTest(StartPageController::class)
@Import(SecurityConfiguration::class, TestClientRegistrationConfiguration::class)
class StartPageControllerTest {
    @Autowired
    private lateinit var mockMvc: MockMvc

    @Test
    fun `should redirect to the Keycloak login when not authenticated`() {
        mockMvc
            .get("/")
            .andExpect {
                status { is3xxRedirection() }
                redirectedUrl("/oauth2/authorization/ciba")
            }
    }

    @Test
    fun `should show the username of the logged in user`() {
        val idToken =
            OidcIdToken
                .withTokenValue("id-token")
                .claim("sub", "a-subject")
                .claim("preferred_username", "max.mustermann.agent")
                .build()
        val user = DefaultOidcUser(listOf(SimpleGrantedAuthority("OIDC_USER")), idToken, "preferred_username")

        val body =
            mockMvc
                .get("/") { with(oidcLogin().oidcUser(user)) }
                .andExpect {
                    status { isOk() }
                    view { name("index") }
                    model { attribute("username", "max.mustermann.agent") }
                }.andReturn()
                .response
                .contentAsString

        body shouldContain "<span>max.mustermann.agent</span>"
        body shouldNotContain "Agentenmodus"
    }

    @Test
    fun `should show the agent mode when an agent logged in as the customer`() {
        val idToken =
            OidcIdToken
                .withTokenValue("id-token")
                .claim("sub", "a-subject")
                .claim("preferred_username", "max.mustermann")
                .claim("act", mapOf("sub" to "an-agent-id", "preferred_username" to "max.mustermann.agent"))
                .build()
        val user = DefaultOidcUser(listOf(SimpleGrantedAuthority("OIDC_USER")), idToken, "preferred_username")

        mockMvc
            .get("/") { with(oidcLogin().oidcUser(user)) }
            .andExpect {
                status { isOk() }
                model { attribute("username", "max.mustermann") }
                model { attribute("agentUsername", "max.mustermann.agent") }
                content { string(containsString("Agentenmodus")) }
            }
    }

    @Test
    fun `should log out at Keycloak and return to the start page`() {
        mockMvc
            .post("/logout") {
                with(oidcLogin().clientRegistration(TestClientRegistrationConfiguration.CIBA_REGISTRATION))
                with(csrf())
            }.andExpect {
                status { is3xxRedirection() }
                redirectedUrlPattern("http://keycloak/logout?id_token_hint=*&post_logout_redirect_uri=http://localhost/")
            }
    }
}
