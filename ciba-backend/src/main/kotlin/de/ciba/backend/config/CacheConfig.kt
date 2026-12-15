package de.ciba.backend.config

import io.micrometer.core.instrument.MeterRegistry
import org.springframework.cache.annotation.CachingConfigurer
import org.springframework.cache.annotation.EnableCaching
import org.springframework.cache.interceptor.CacheErrorHandler
import org.springframework.context.annotation.Configuration

/** Caching for all modules; a failing cache is logged and counted instead of failing the call. */
@Configuration
@EnableCaching
class CacheConfig(
    private val registry: MeterRegistry,
) : CachingConfigurer {
    override fun errorHandler(): CacheErrorHandler = MeteredCacheErrorHandler(registry)
}
