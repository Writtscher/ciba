package de.ciba.backend.permission.config

import io.github.oshai.kotlinlogging.KotlinLogging
import io.micrometer.core.instrument.MeterRegistry
import org.springframework.cache.Cache
import org.springframework.cache.interceptor.CacheErrorHandler

/** A failing cache does not fail the call: the error is logged and counted, the store is used. */
class PermissionCacheErrorHandler(
    private val registry: MeterRegistry,
) : CacheErrorHandler {
    override fun handleCacheGetError(exception: RuntimeException, cache: Cache, key: Any) = record(exception, cache, "get")

    override fun handleCachePutError(exception: RuntimeException, cache: Cache, key: Any, value: Any?) =
        record(exception, cache, "put")

    override fun handleCacheEvictError(exception: RuntimeException, cache: Cache, key: Any) = record(exception, cache, "evict")

    override fun handleCacheClearError(exception: RuntimeException, cache: Cache) = record(exception, cache, "clear")

    private fun record(exception: RuntimeException, cache: Cache, operation: String) {
        log.warn(exception) { "Cache [${cache.name}] failed on [$operation]" }
        registry.counter(METRIC, "cache", cache.name).increment()
    }

    private companion object {
        const val METRIC = "ciba.permission.cache.errors"
        val log = KotlinLogging.logger {}
    }
}
