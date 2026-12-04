package de.congstar.ciba.dashboard

import io.mockk.clearMocks
import io.mockk.every
import io.mockk.just
import io.mockk.mockk
import io.mockk.Runs
import io.mockk.verify
import org.junit.jupiter.api.BeforeEach
import org.junit.jupiter.api.Test
import org.springframework.beans.factory.annotation.Autowired
import org.springframework.boot.test.context.TestConfiguration
import org.springframework.boot.webmvc.test.autoconfigure.WebMvcTest
import org.springframework.context.annotation.Bean
import org.springframework.context.annotation.Import
import org.springframework.security.test.web.servlet.request.SecurityMockMvcRequestPostProcessors.csrf
import org.springframework.security.test.web.servlet.request.SecurityMockMvcRequestPostProcessors.oidcLogin
import org.springframework.test.web.servlet.MockMvc
import org.springframework.test.web.servlet.get
import org.springframework.test.web.servlet.post

@WebMvcTest(CibaController::class)
@Import(
    SecurityConfiguration::class,
    TestClientRegistrationConfiguration::class,
    CibaControllerTest.CibaRequestClientConfiguration::class,
)
class CibaControllerTest {
    @Autowired
    private lateinit var mockMvc: MockMvc

    @Autowired
    private lateinit var cibaRequestClient: CibaRequestClient

    private val login = oidcLogin().clientRegistration(TestClientRegistrationConfiguration.CIBA_REGISTRATION)

    @BeforeEach
    fun setUp() {
        clearMocks(cibaRequestClient)
        every { cibaRequestClient.approve(any(), any()) } just Runs
        every { cibaRequestClient.deny(any(), any()) } just Runs
    }

    @Test
    fun `should show the CIBA page`() {
        mockMvc
            .get("/ciba") { with(login) }
            .andExpect {
                status { isOk() }
                view { name("ciba") }
            }
    }

    @Test
    fun `should return the pending requests of the customer`() {
        every { cibaRequestClient.pendingRequests(any()) } returns
            listOf(CibaRequest("a-request-id", "max.mustermann.agent", 1_000, 301_000))

        mockMvc
            .get("/ciba/requests") { with(login) }
            .andExpect {
                status { isOk() }
                jsonPath("$[0].id") { value("a-request-id") }
                jsonPath("$[0].agentUsername") { value("max.mustermann.agent") }
            }
    }

    @Test
    fun `should approve a request and return to the CIBA page`() {
        mockMvc
            .post("/ciba/requests/a-request-id/approve") { with(login); with(csrf()) }
            .andExpect { redirectedUrl("/ciba") }

        verify { cibaRequestClient.approve(any(), "a-request-id") }
    }

    @Test
    fun `should deny a request and return to the CIBA page`() {
        mockMvc
            .post("/ciba/requests/a-request-id/deny") { with(login); with(csrf()) }
            .andExpect { redirectedUrl("/ciba") }

        verify { cibaRequestClient.deny(any(), "a-request-id") }
    }

    @Test
    fun `should reject a decision without CSRF token`() {
        mockMvc
            .post("/ciba/requests/a-request-id/approve") { with(login) }
            .andExpect { status { isForbidden() } }

        verify(exactly = 0) { cibaRequestClient.approve(any(), any()) }
    }

    @TestConfiguration
    class CibaRequestClientConfiguration {
        @Bean
        fun cibaRequestClient(): CibaRequestClient = mockk()
    }
}
