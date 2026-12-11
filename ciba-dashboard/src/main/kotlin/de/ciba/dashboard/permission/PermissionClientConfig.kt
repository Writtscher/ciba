package de.ciba.dashboard.permission

import ciba.permission.v1.PermissionServiceGrpc
import org.springframework.context.annotation.Configuration
import org.springframework.grpc.client.ImportGrpcClients

/**
 * Registers a blocking stub of the `PermissionService` of ciba-user-permission-service as a bean,
 * on the channel `permission-service` (`spring.grpc.client.channel.permission-service`).
 */
@Configuration(proxyBeanMethods = false)
@ImportGrpcClients(
    target = "permission-service",
    types = [PermissionServiceGrpc.PermissionServiceBlockingStub::class],
)
class PermissionClientConfig
