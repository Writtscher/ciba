package de.ciba.dashboard.adapter.inbound.web

import org.junit.jupiter.api.Test
import org.springframework.beans.factory.annotation.Autowired
import org.springframework.boot.webmvc.test.autoconfigure.WebMvcTest
import org.springframework.test.web.servlet.MockMvc
import org.springframework.test.web.servlet.get

@WebMvcTest(IndexController::class)
class IndexControllerTest {
    @Autowired
    private lateinit var mockMvc: MockMvc

    @Test
    fun `should forward the root path to index html`() {
        mockMvc
            .get("/")
            .andExpect {
                status { isOk() }
                forwardedUrl("/index.html")
            }
    }
}
