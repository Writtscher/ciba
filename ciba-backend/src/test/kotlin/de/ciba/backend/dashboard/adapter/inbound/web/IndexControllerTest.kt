package de.ciba.backend.dashboard.adapter.inbound.web

import de.ciba.backend.dashboard.config.SecurityTestConfig
import org.junit.jupiter.api.Test
import org.springframework.beans.factory.annotation.Autowired
import org.springframework.boot.webmvc.test.autoconfigure.WebMvcTest
import org.springframework.context.annotation.Import
import org.springframework.http.MediaType
import org.springframework.security.test.web.servlet.request.SecurityMockMvcRequestPostProcessors.oidcLogin
import org.springframework.test.web.servlet.MockMvc
import org.springframework.test.web.servlet.get

@WebMvcTest(IndexController::class)
@Import(SecurityTestConfig::class)
class IndexControllerTest {
    @Autowired
    private lateinit var mockMvc: MockMvc

    @Test
    fun `index forwards to index html when logged in`() {
        // when / then
        mockMvc
            .get("/") { with(oidcLogin()) }
            .andExpect {
                status { isOk() }
                forwardedUrl("/index.html")
            }
    }

    @Test
    fun `index redirects to the Keycloak login without login`() {
        // when / then
        mockMvc
            .get("/") { accept = MediaType.TEXT_HTML }
            .andExpect {
                status { is3xxRedirection() }
                redirectedUrl("/oauth2/authorization/keycloak")
            }
    }
}
