package de.ciba.backend.event.adapter.outbound.jdbc

import io.kotest.matchers.collections.shouldContainExactly
import org.junit.jupiter.api.Test
import org.springframework.beans.factory.annotation.Autowired
import org.springframework.boot.jdbc.test.autoconfigure.AutoConfigureTestDatabase
import org.springframework.boot.jdbc.test.autoconfigure.JdbcTest
import org.springframework.boot.testcontainers.service.connection.ServiceConnection
import org.springframework.jdbc.core.simple.JdbcClient
import org.springframework.test.context.TestPropertySource
import org.testcontainers.junit.jupiter.Container
import org.testcontainers.junit.jupiter.Testcontainers
import org.testcontainers.postgresql.PostgreSQLContainer

/** A volume migrated by the old Go service already has the table and indexes; Liquibase must accept it. */
@JdbcTest
@AutoConfigureTestDatabase(replace = AutoConfigureTestDatabase.Replace.NONE)
@Testcontainers(disabledWithoutDocker = true)
@TestPropertySource(properties = ["spring.liquibase.enabled=true"])
class LegacyUserEventSchemaTest {
    @Autowired
    private lateinit var jdbcClient: JdbcClient

    @Test
    fun `liquibase marks the changesets as run when the legacy table and indexes exist`() {
        // when
        val execTypes = jdbcClient
            .sql("SELECT exectype FROM events.databasechangelog ORDER BY orderexecuted")
            .query(String::class.java)
            .list()

        // then
        execTypes shouldContainExactly listOf("MARK_RAN", "MARK_RAN")
    }

    companion object {
        @Container
        @ServiceConnection
        @JvmStatic
        val postgres = PostgreSQLContainer("postgres:17").withInitScript("legacy-user-event-schema.sql")
    }
}
