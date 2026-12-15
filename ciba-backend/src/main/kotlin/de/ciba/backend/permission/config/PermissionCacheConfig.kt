package de.ciba.backend.permission.config

import io.micrometer.core.instrument.MeterRegistry
import org.springframework.cache.annotation.CachingConfigurer
import org.springframework.cache.annotation.EnableCaching
import org.springframework.cache.interceptor.CacheErrorHandler
import org.springframework.context.annotation.Configuration

@Configuration
@EnableCaching
class PermissionCacheConfig(
    private val registry: MeterRegistry,
) : CachingConfigurer {
    override fun errorHandler(): CacheErrorHandler = PermissionCacheErrorHandler(registry)
}
