package de.ciba.dashboard.permission

import ciba.permission.v1.GetPermissionsRequest
import ciba.permission.v1.GetPermissionsResponse
import ciba.permission.v1.PermissionServiceGrpc
import ciba.permission.v1.getPermissionsResponse
import io.grpc.ManagedChannel
import io.grpc.Server
import io.grpc.Status
import io.grpc.inprocess.InProcessChannelBuilder
import io.grpc.inprocess.InProcessServerBuilder
import io.grpc.stub.StreamObserver
import org.junit.jupiter.api.Test
import org.springframework.beans.factory.annotation.Autowired
import org.springframework.boot.test.context.TestConfiguration
import org.springframework.boot.webmvc.test.autoconfigure.WebMvcTest
import org.springframework.context.annotation.Bean
import org.springframework.context.annotation.Import
import org.springframework.test.json.JsonCompareMode
import org.springframework.test.web.servlet.MockMvc
import org.springframework.test.web.servlet.get

@WebMvcTest(PermissionTestController::class)
@Import(PermissionTestControllerTest.FakePermissionServiceConfig::class)
class PermissionTestControllerTest {
    @Autowired
    private lateinit var mockMvc: MockMvc

    @Test
    fun `getPermissions returns the permissions of the user`() {
        // when / then
        mockMvc
            .get("/api/test/permissions/alice")
            .andExpect {
                status { isOk() }
                content { json("""{"userId":"alice","permissions":["users:read","users:write"]}""", JsonCompareMode.STRICT) }
            }
    }

    @Test
    fun `getPermissions answers 400 on INVALID_ARGUMENT`() {
        // when / then
        mockMvc
            .get("/api/test/permissions/$INVALID_USER")
            .andExpect {
                status { isBadRequest() }
                content { string("user_id is blank") }
            }
    }

    @Test
    fun `getPermissions answers 503 on UNAVAILABLE`() {
        // when / then
        mockMvc
            .get("/api/test/permissions/$UNAVAILABLE_USER")
            .andExpect {
                status { isServiceUnavailable() }
                content { string("valkey down") }
            }
    }

    @Test
    fun `getPermissions answers 502 on other errors`() {
        // when / then
        mockMvc
            .get("/api/test/permissions/$FAILING_USER")
            .andExpect {
                status { isBadGateway() }
                content { string("store failed") }
            }
    }

    private companion object {
        const val INVALID_USER = "invalid"
        const val UNAVAILABLE_USER = "unavailable"
        const val FAILING_USER = "failing"
    }

    @TestConfiguration(proxyBeanMethods = false)
    class FakePermissionServiceConfig {
        @Bean(destroyMethod = "shutdownNow")
        fun fakePermissionServer(): Server =
            InProcessServerBuilder
                .forName(SERVER_NAME)
                .directExecutor()
                .addService(FakePermissionService())
                .build()
                .start()

        @Bean(destroyMethod = "shutdownNow")
        fun fakePermissionChannel(fakePermissionServer: Server): ManagedChannel =
            InProcessChannelBuilder
                .forName(SERVER_NAME)
                .directExecutor()
                .build()

        @Bean
        fun permissionServiceStub(fakePermissionChannel: ManagedChannel): PermissionServiceGrpc.PermissionServiceBlockingStub =
            PermissionServiceGrpc.newBlockingStub(fakePermissionChannel)

        private companion object {
            const val SERVER_NAME = "permission-test-controller-test"
        }
    }

    private class FakePermissionService : PermissionServiceGrpc.PermissionServiceImplBase() {
        override fun getPermissions(
            request: GetPermissionsRequest,
            responseObserver: StreamObserver<GetPermissionsResponse>,
        ) {
            val error =
                when (request.userId) {
                    INVALID_USER -> Status.INVALID_ARGUMENT.withDescription("user_id is blank")
                    UNAVAILABLE_USER -> Status.UNAVAILABLE.withDescription("valkey down")
                    FAILING_USER -> Status.INTERNAL.withDescription("store failed")
                    else -> null
                }
            if (error != null) {
                responseObserver.onError(error.asRuntimeException())
                return
            }
            responseObserver.onNext(
                getPermissionsResponse {
                    userId = request.userId
                    permissions += listOf("users:read", "users:write")
                },
            )
            responseObserver.onCompleted()
        }
    }
}
