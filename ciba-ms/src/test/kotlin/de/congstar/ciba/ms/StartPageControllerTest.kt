package de.congstar.ciba.ms

import io.kotest.matchers.string.shouldContain
import org.junit.jupiter.api.Test
import org.springframework.beans.factory.annotation.Autowired
import org.springframework.boot.test.context.TestConfiguration
import org.springframework.boot.webmvc.test.autoconfigure.WebMvcTest
import org.springframework.context.annotation.Bean
import org.springframework.context.annotation.Import
import org.springframework.security.core.authority.SimpleGrantedAuthority
import org.springframework.security.oauth2.client.registration.ClientRegistration
import org.springframework.security.oauth2.client.registration.ClientRegistrationRepository
import org.springframework.security.oauth2.client.registration.InMemoryClientRegistrationRepository
import org.springframework.security.oauth2.core.AuthorizationGrantType
import org.springframework.security.oauth2.core.oidc.OidcIdToken
import org.springframework.security.oauth2.core.oidc.user.DefaultOidcUser
import org.springframework.security.test.web.servlet.request.SecurityMockMvcRequestPostProcessors.oidcLogin
import org.springframework.test.web.servlet.MockMvc
import org.springframework.test.web.servlet.get

@WebMvcTest(StartPageController::class)
@Import(SecurityConfiguration::class, StartPageControllerTest.ClientRegistrationConfiguration::class)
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
    }

    @TestConfiguration
    class ClientRegistrationConfiguration {
        @Bean
        fun clientRegistrationRepository(): ClientRegistrationRepository =
            InMemoryClientRegistrationRepository(
                ClientRegistration
                    .withRegistrationId("ciba")
                    .clientId("ciba")
                    .clientSecret("a-secret")
                    .authorizationGrantType(AuthorizationGrantType.AUTHORIZATION_CODE)
                    .redirectUri("{baseUrl}/login/oauth2/code/{registrationId}")
                    .authorizationUri("http://keycloak/auth")
                    .tokenUri("http://keycloak/token")
                    .build(),
            )
    }
}
