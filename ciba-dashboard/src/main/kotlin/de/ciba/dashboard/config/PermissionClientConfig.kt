package de.ciba.dashboard.config

import ciba.permission.v1.PermissionServiceGrpc
import ciba.permission.v1.PermissionServiceGrpc.PermissionServiceBlockingStub
import org.springframework.context.annotation.Bean
import org.springframework.context.annotation.Configuration
import org.springframework.grpc.client.GrpcChannelFactory

/**
 * Registers a blocking stub of the `PermissionService` of ciba-user-permission-service, on the
 * channel `permission-service` (`spring.grpc.client.channel.permission-service`). A plain `@Bean`
 * instead of `@ImportGrpcClients`, so the IDE sees the bean.
 */
@Configuration(proxyBeanMethods = false)
class PermissionClientConfig {
    @Bean
    fun permissionServiceStub(channelFactory: GrpcChannelFactory): PermissionServiceBlockingStub =
        PermissionServiceGrpc.newBlockingStub(channelFactory.createChannel(CHANNEL))

    private companion object {
        const val CHANNEL = "permission-service"
    }
}
