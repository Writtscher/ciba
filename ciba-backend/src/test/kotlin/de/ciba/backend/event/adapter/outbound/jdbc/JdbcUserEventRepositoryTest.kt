package de.ciba.backend.event.adapter.outbound.jdbc

import de.ciba.backend.event.UserEvent
import io.kotest.matchers.collections.shouldContainExactly
import io.kotest.matchers.shouldBe
import org.junit.jupiter.api.Test
import org.springframework.beans.factory.annotation.Autowired
import org.springframework.boot.jackson.autoconfigure.JacksonAutoConfiguration
import org.springframework.boot.jdbc.test.autoconfigure.AutoConfigureTestDatabase
import org.springframework.boot.jdbc.test.autoconfigure.JdbcTest
import org.springframework.boot.autoconfigure.ImportAutoConfiguration
import org.springframework.boot.testcontainers.service.connection.ServiceConnection
import org.springframework.context.annotation.Import
import org.springframework.jdbc.core.simple.JdbcClient
import org.springframework.test.context.TestPropertySource
import org.testcontainers.junit.jupiter.Container
import org.testcontainers.junit.jupiter.Testcontainers
import org.testcontainers.postgresql.PostgreSQLContainer
import java.time.Instant

@JdbcTest
@AutoConfigureTestDatabase(replace = AutoConfigureTestDatabase.Replace.NONE)
@ImportAutoConfiguration(JacksonAutoConfiguration::class)
@Import(JdbcUserEventRepository::class)
@Testcontainers(disabledWithoutDocker = true)
@TestPropertySource(properties = ["spring.liquibase.enabled=true"])
class JdbcUserEventRepositoryTest {
    @Autowired
    private lateinit var jdbcClient: JdbcClient

    @Autowired
    private lateinit var repository: JdbcUserEventRepository

    @Test
    fun `save and findSince round-trip all fields`() {
        // given
        val event = event("1", "2026-12-10T08:00:00Z").copy(
            realmId = "r", clientId = "c", userId = "u", sessionId = "s", ipAddress = "127.0.0.1",
            error = "e", details = mapOf("username" to "max"),
        )
        repository.save(event)

        // when
        val found = repository.findSince("ciba", Instant.parse("2026-12-01T00:00:00Z"), 1000)

        // then
        found shouldContainExactly listOf(event)
    }

    @Test
    fun `save ignores a duplicate id`() {
        // given
        repository.save(event("1", "2026-12-10T08:00:00Z"))

        // when
        repository.save(event("1", "2026-12-10T08:00:00Z").copy(type = "OTHER"))

        // then
        repository.findSince("ciba", Instant.EPOCH, 1000).map { it.type } shouldBe listOf("LOGIN")
    }

    @Test
    fun `findSince filters by realm and time, newest first, limited`() {
        // given
        repository.save(event("old", "2026-11-01T00:00:00Z"))
        repository.save(event("a", "2026-12-10T08:00:00Z"))
        repository.save(event("b", "2026-12-11T08:00:00Z"))
        repository.save(event("other", "2026-12-11T08:00:00Z").copy(realmName = "master"))

        // when
        val found = repository.findSince("ciba", Instant.parse("2026-12-01T00:00:00Z"), 1)

        // then
        found.map { it.id } shouldBe listOf("b")
    }

    @Test
    fun `an event without time and details is stored but not found by time`() {
        // given
        repository.save(UserEvent("n", null, "LOGIN", null, "ciba", null, null, null, null, null, emptyMap()))

        // when
        val found = repository.findSince("ciba", Instant.EPOCH, 1000)

        // then
        found shouldBe emptyList()
        jdbcClient.sql("SELECT count(*) FROM user_event WHERE id = 'n'").query(Int::class.java).single() shouldBe 1
    }

    private fun event(id: String, time: String) =
        UserEvent(id, Instant.parse(time), "LOGIN", null, "ciba", null, null, null, null, null, emptyMap())

    companion object {
        @Container
        @ServiceConnection
        @JvmStatic
        val postgres = PostgreSQLContainer("postgres:17").withInitScript("init-events-schema.sql")
    }
}
