package de.ciba.dashboard.permission

import ciba.permission.v1.GetPermissionsRequest
import ciba.permission.v1.PermissionServiceGrpc.PermissionServiceBlockingStub
import ciba.permission.v1.getPermissionsResponse
import io.grpc.Status
import io.kotest.matchers.shouldBe
import io.mockk.clearMocks
import io.mockk.every
import io.mockk.mockk
import io.mockk.slot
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
@Import(PermissionTestControllerTest.StubConfig::class)
class PermissionTestControllerTest {
    @Autowired
    private lateinit var mockMvc: MockMvc

    @Autowired
    private lateinit var permissionService: PermissionServiceBlockingStub

    @BeforeEach
    fun resetStub() {
        clearMocks(permissionService)
    }

    @Test
    fun `getPermissions returns the permissions of the user`() {
        // given
        val request = slot<GetPermissionsRequest>()
        every { permissionService.getPermissions(capture(request)) } returns
            getPermissionsResponse {
                userId = "alice"
                permissions += listOf("users:read", "users:write")
            }

        // when
        val response = mockMvc
            .get("/api/test/permissions/alice")
            .andReturn()
            .response

        // then
        response.status shouldBe 200
        response.contentAsString shouldBe """{"permissions":["users:read","users:write"],"userId":"alice"}"""
        request.captured.userId shouldBe "alice"
    }

    @ParameterizedTest
    @CsvSource(
        "INVALID_ARGUMENT, 400",
        "UNAVAILABLE, 503",
        "INTERNAL, 502",
        "DEADLINE_EXCEEDED, 502",
    )
    fun `getPermissions maps the gRPC status to an HTTP status`(
        grpcCode: Status.Code,
        httpStatus: Int,
    ) {
        // given
        every {
            permissionService.getPermissions(any())
        } throws Status.fromCode(grpcCode).withDescription("reason").asRuntimeException()

        // when
        val response = mockMvc
            .get("/api/test/permissions/alice")
            .andReturn()
            .response

        // then
        response.status shouldBe httpStatus
        response.contentAsString shouldBe "reason"
    }

    @TestConfiguration(proxyBeanMethods = false)
    class StubConfig {
        @Bean
        fun permissionServiceStub(): PermissionServiceBlockingStub = mockk()
    }
}
