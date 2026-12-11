package de.ciba.dashboard.adapter.inbound.web

import de.ciba.dashboard.application.port.inbound.GetPermissionsUseCase
import de.ciba.dashboard.domain.PermissionLookupException
import de.ciba.dashboard.domain.PermissionLookupException.Reason
import de.ciba.dashboard.domain.Permissions
import io.kotest.matchers.shouldBe
import io.mockk.clearMocks
import io.mockk.every
import io.mockk.mockk
import org.junit.jupiter.api.BeforeEach
import org.junit.jupiter.api.Test
import org.junit.jupiter.params.ParameterizedTest
import org.junit.jupiter.params.provider.CsvSource
import org.springframework.beans.factory.annotation.Autowired
import org.springframework.boot.test.context.TestConfiguration
import org.springframework.boot.webmvc.test.autoconfigure.WebMvcTest
import org.springframework.context.annotation.Bean
import org.springframework.context.annotation.Import
import org.springframework.test.web.servlet.MockMvc
import org.springframework.test.web.servlet.get

@WebMvcTest(PermissionTestController::class)
@Import(PermissionTestControllerTest.UseCaseConfig::class)
class PermissionTestControllerTest {
    @Autowired
    private lateinit var getPermissionsUseCase: GetPermissionsUseCase

    @Autowired
    private lateinit var mockMvc: MockMvc

    @BeforeEach
    fun resetUseCase() {
        clearMocks(getPermissionsUseCase)
    }

    @Test
    fun `getPermissions returns the permissions of the user`() {
        // given
        every {
            getPermissionsUseCase.getPermissions("alice")
        } returns Permissions(listOf("users:read", "users:write"), "alice")

        // when
        val response = mockMvc
            .get("/api/test/permissions/alice")
            .andReturn()
            .response

        // then
        response.status shouldBe 200
        response.contentAsString shouldBe """{"permissions":["users:read","users:write"],"userId":"alice"}"""
    }

    @ParameterizedTest
    @CsvSource(
        "INVALID_REQUEST, 400",
        "UNAVAILABLE, 503",
        "FAILED, 502",
    )
    fun `getPermissions maps a failed lookup to an HTTP status`(
        reason: Reason,
        httpStatus: Int,
    ) {
        // given
        every {
            getPermissionsUseCase.getPermissions("alice")
        } throws PermissionLookupException("lookup failed", null, reason)

        // when
        val response = mockMvc
            .get("/api/test/permissions/alice")
            .andReturn()
            .response

        // then
        response.status shouldBe httpStatus
        response.contentAsString shouldBe "lookup failed"
    }

    @TestConfiguration(proxyBeanMethods = false)
    class UseCaseConfig {
        @Bean
        fun getPermissionsUseCase(): GetPermissionsUseCase = mockk()
    }
}
