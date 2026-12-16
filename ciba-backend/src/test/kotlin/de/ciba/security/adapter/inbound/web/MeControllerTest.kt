package de.ciba.security.adapter.inbound.web

import de.ciba.security.SecurityTestConfig
import org.hamcrest.Matchers.startsWith
import org.junit.jupiter.api.Test
import org.springframework.beans.factory.annotation.Autowired
import org.springframework.boot.webmvc.test.autoconfigure.WebMvcTest
import org.springframework.context.annotation.Import
import org.springframework.http.MediaType
import org.springframework.security.core.authority.SimpleGrantedAuthority
import org.springframework.security.test.web.servlet.request.SecurityMockMvcRequestPostProcessors.jwt
import org.springframework.test.json.JsonCompareMode
import org.springframework.test.web.servlet.MockMvc
import org.springframework.test.web.servlet.get

@WebMvcTest(MeController::class)
@Import(SecurityTestConfig::class)
class MeControllerTest {
    @Autowired
    private lateinit var mockMvc: MockMvc

    @Test
    fun `me returns the user of the token with permissions without the role`() {
        // given
        val token = jwt()
            .jwt {
                it
                    .subject("6f1c2a3e")
                    .claim("preferred_username", "max.mustermann")
                    .claim("email", "max.mustermann@example.com")
                    .claim("given_name", "Max")
                    .claim("family_name", "Mustermann")
            }.authorities(SimpleGrantedAuthority("ROLE_USER"), SimpleGrantedAuthority("users:read"))

        // when / then
        mockMvc
            .get("/api/me") { with(token) }
            .andExpect {
                status { isOk() }
                content {
                    json(
                        """
                        {"email":"max.mustermann@example.com","firstName":"Max","id":"6f1c2a3e",
                         "lastName":"Mustermann","permissions":["users:read"],"username":"max.mustermann"}
                        """,
                        JsonCompareMode.STRICT,
                    )
                }
            }
    }

    @Test
    fun `me returns 401 without token`() {
        // when / then
        mockMvc
            .get("/api/me") { accept = MediaType.TEXT_HTML }
            .andExpect {
                status { isUnauthorized() }
                header { string("WWW-Authenticate", startsWith("Bearer")) }
            }
    }
}
