package de.ciba.backend.permission.config

import io.micrometer.core.instrument.MeterRegistry
import org.springframework.boot.cache.autoconfigure.RedisCacheManagerBuilderCustomizer
import org.springframework.cache.annotation.CachingConfigurer
import org.springframework.cache.annotation.EnableCaching
import org.springframework.cache.interceptor.CacheErrorHandler
import org.springframework.context.annotation.Bean
import org.springframework.context.annotation.Configuration
import org.springframework.data.redis.cache.RedisCacheWriter
import org.springframework.data.redis.connection.RedisConnectionFactory

@Configuration
@EnableCaching
class PermissionCacheConfig(
    private val registry: MeterRegistry,
) : CachingConfigurer {
    override fun errorHandler(): CacheErrorHandler = PermissionCacheErrorHandler(registry)

    /**
     * Spring Data Redis writes cache entries asynchronously by default; permissions that were just
     * set must be visible to the next read, so writes are immediate.
     */
    @Bean
    fun immediateRedisCacheWrites(connectionFactory: RedisConnectionFactory) =
        RedisCacheManagerBuilderCustomizer { builder ->
            builder.cacheWriter(RedisCacheWriter.create(connectionFactory) { it.immediateWrites() })
        }
}
