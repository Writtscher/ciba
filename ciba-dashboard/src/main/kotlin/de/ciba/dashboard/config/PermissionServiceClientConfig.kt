package de.ciba.dashboard.config

import ciba.permission.v1.PermissionServiceGrpc
import ciba.permission.v1.PermissionServiceGrpc.PermissionServiceBlockingStub
import org.springframework.context.annotation.Bean
import org.springframework.context.annotation.Configuration
import org.springframework.grpc.client.GrpcChannelFactory

@Configuration(proxyBeanMethods = false)
class PermissionServiceClientConfig {
    @Bean
    fun permissionServiceStub(channelFactory: GrpcChannelFactory): PermissionServiceBlockingStub =
        PermissionServiceGrpc.newBlockingStub(channelFactory.createChannel(CHANNEL))

    private companion object {
        const val CHANNEL = "permission-service"
    }
}
