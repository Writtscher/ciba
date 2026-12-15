package de.ciba.backend.event.adapter.outbound.jdbc

import de.ciba.backend.event.UserEvent
import de.ciba.backend.event.application.port.outbound.UserEventRepository
import org.springframework.jdbc.core.simple.JdbcClient
import org.springframework.stereotype.Repository
import tools.jackson.databind.json.JsonMapper
import tools.jackson.module.kotlin.readValue
import java.sql.ResultSet
import java.time.Instant
import java.time.OffsetDateTime
import java.time.ZoneOffset

/** The user events in the table `user_event`. */
@Repository
class JdbcUserEventRepository(
    private val jdbcClient: JdbcClient,
    private val jsonMapper: JsonMapper,
) : UserEventRepository {
    override fun save(event: UserEvent) {
        jdbcClient
            .sql(INSERT)
            .param("id", event.id)
            .param("time", event.time?.atOffset(ZoneOffset.UTC))
            .param("type", event.type)
            .param("realmId", event.realmId)
            .param("realmName", event.realmName)
            .param("clientId", event.clientId)
            .param("userId", event.userId)
            .param("sessionId", event.sessionId)
            .param("ipAddress", event.ipAddress)
            .param("error", event.error)
            .param("details", event.details.takeIf { it.isNotEmpty() }?.let(jsonMapper::writeValueAsString))
            .update()
    }

    override fun findSince(realm: String, since: Instant, limit: Int): List<UserEvent> =
        jdbcClient
            .sql(SELECT_SINCE)
            .param("realm", realm)
            .param("since", since.atOffset(ZoneOffset.UTC))
            .param("limit", limit)
            .query { rs, _ -> toUserEvent(rs) }
            .list()

    private fun toUserEvent(rs: ResultSet) =
        UserEvent(
            id = rs.getString("id"),
            time = rs.getObject("time", OffsetDateTime::class.java)?.toInstant(),
            type = rs.getString("type"),
            realmId = rs.getString("realm_id"),
            realmName = rs.getString("realm_name"),
            clientId = rs.getString("client_id"),
            userId = rs.getString("user_id"),
            sessionId = rs.getString("session_id"),
            ipAddress = rs.getString("ip_address"),
            error = rs.getString("error"),
            details = rs.getString("details")?.let { jsonMapper.readValue<Map<String, String>>(it) }.orEmpty(),
        )

    private companion object {
        const val INSERT = """
            INSERT INTO user_event (id, time, type, realm_id, realm_name, client_id, user_id, session_id, ip_address, error, details)
            VALUES (:id, :time, :type, :realmId, :realmName, :clientId, :userId, :sessionId, :ipAddress, :error, CAST(:details AS jsonb))
            ON CONFLICT (id) DO NOTHING
        """
        const val SELECT_SINCE = """
            SELECT id, time, type, realm_id, realm_name, client_id, user_id, session_id, ip_address, error, details
            FROM user_event
            WHERE realm_name = :realm AND time >= :since
            ORDER BY time DESC, id
            LIMIT :limit
        """
    }
}
