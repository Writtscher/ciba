package de.ciba.dashboard.adapter.inbound.web

import de.ciba.security.SecurityTestConfig
import org.junit.jupiter.api.Test
import org.springframework.beans.factory.annotation.Autowired
import org.springframework.boot.webmvc.test.autoconfigure.WebMvcTest
import org.springframework.context.annotation.Import
import org.springframework.test.web.servlet.MockMvc
import org.springframework.test.web.servlet.get

@WebMvcTest(IndexController::class)
@Import(SecurityTestConfig::class)
class IndexControllerTest {
    @Autowired
    private lateinit var mockMvc: MockMvc

    @Test
    fun `index forwards to index html without token`() {
        // when / then
        mockMvc
            .get("/")
            .andExpect {
                status { isOk() }
                forwardedUrl("/index.html")
            }
    }
}
