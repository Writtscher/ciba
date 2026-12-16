package de.ciba.event.adapter.inbound.web

import de.ciba.event.FindUserEventsUseCase
import de.ciba.event.UserEvent
import de.ciba.security.SecurityTestConfig
import de.ciba.security.domain.Permission
import io.mockk.every
import io.mockk.mockk
import org.junit.jupiter.api.Test
import org.junit.jupiter.params.ParameterizedTest
import org.junit.jupiter.params.provider.ValueSource
import org.springframework.beans.factory.annotation.Autowired
import org.springframework.boot.test.context.TestConfiguration
import org.springframework.boot.webmvc.test.autoconfigure.WebMvcTest
import org.springframework.context.annotation.Bean
import org.springframework.context.annotation.Import
import org.springframework.security.core.authority.SimpleGrantedAuthority
import org.springframework.security.test.web.servlet.request.SecurityMockMvcRequestPostProcessors.jwt
import org.springframework.test.json.JsonCompareMode
import org.springframework.test.web.servlet.MockMvc
import org.springframework.test.web.servlet.get
import java.time.Instant

@WebMvcTest(UserEventController::class)
@Import(SecurityTestConfig::class, UserEventControllerTest.Mocks::class)
class UserEventControllerTest {
    @TestConfiguration
    class Mocks {
        @Bean
        fun findUserEventsUseCase(): FindUserEventsUseCase = mockk()
    }

    private val reader = jwt().authorities(SimpleGrantedAuthority(Permission.EVENTS_READ))

    @Autowired
    private lateinit var mockMvc: MockMvc

    @Autowired
    private lateinit var findUserEventsUseCase: FindUserEventsUseCase

    @Test
    fun `events returns the events of the realm, empty fields left out`() {
        // given
        every { findUserEventsUseCase.findUserEvents("ciba", 7) } returns listOf(
            UserEvent(
                "1", Instant.parse("2026-12-03T08:30:00Z"), "LOGIN_ERROR", null, "ciba", "ciba-dashboard",
                null, null, null, "invalid_user_credentials", mapOf("username" to "max"),
            ),
        )

        // when / then
        mockMvc
            .get("/api/events?realm=ciba") { with(reader) }
            .andExpect {
                status { isOk() }
                content {
                    json(
                        """
                        [{"id":"1","time":"2026-12-03T08:30:00Z","type":"LOGIN_ERROR","realmName":"ciba",
                          "clientId":"ciba-dashboard","error":"invalid_user_credentials","details":{"username":"max"}}]
                        """,
                        JsonCompareMode.STRICT,
                    )
                }
            }
    }

    @Test
    fun `events passes days`() {
        // given
        every { findUserEventsUseCase.findUserEvents("ciba", 90) } returns emptyList()

        // when / then
        mockMvc
            .get("/api/events?realm=ciba&days=90") { with(reader) }
            .andExpect {
                status { isOk() }
                content { json("[]") }
            }
    }

    @ParameterizedTest
    @ValueSource(strings = ["realm=ciba&days=0", "realm=ciba&days=91", "realm=ciba&days=abc", "realm=", "days=7"])
    fun `events rejects invalid parameters with 400`(query: String) {
        // when / then
        mockMvc
            .get("/api/events?$query") { with(reader) }
            .andExpect { status { isBadRequest() } }
    }

    @Test
    fun `events returns 403 without the permission events read`() {
        // when / then
        mockMvc
            .get("/api/events?realm=ciba") { with(jwt().authorities(SimpleGrantedAuthority("users:read"))) }
            .andExpect { status { isForbidden() } }
    }

    @Test
    fun `events returns 401 without token`() {
        // when / then
        mockMvc
            .get("/api/events?realm=ciba")
            .andExpect { status { isUnauthorized() } }
    }
}
