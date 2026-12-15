package de.ciba.backend.permission.config

import io.kotest.matchers.shouldBe
import io.micrometer.core.instrument.simple.SimpleMeterRegistry
import io.mockk.every
import io.mockk.mockk
import org.junit.jupiter.api.Test
import org.springframework.cache.Cache

class PermissionCacheErrorHandlerTest {
    private val registry = SimpleMeterRegistry()
    private val handler = PermissionCacheErrorHandler(registry)
    private val cache = mockk<Cache> { every { name } returns "permissions" }

    @Test
    fun `get and put errors are swallowed and counted`() {
        // when
        handler.handleCacheGetError(RuntimeException("down"), cache, "alice")
        handler.handleCachePutError(RuntimeException("down"), cache, "alice", null)

        // then
        registry.counter("ciba.permission.cache.errors", "cache", "permissions").count() shouldBe 2.0
    }
}
