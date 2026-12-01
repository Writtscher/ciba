package de.congstar.ciba.keycloak.mapper

import io.kotest.matchers.collections.shouldContain
import io.kotest.matchers.maps.shouldNotContainKey
import io.kotest.matchers.shouldBe
import io.mockk.every
import io.mockk.mockk
import org.junit.jupiter.api.Test
import org.keycloak.models.ClientSessionContext
import org.keycloak.models.KeycloakSession
import org.keycloak.models.ProtocolMapperModel
import org.keycloak.models.UserSessionModel
import org.keycloak.protocol.ProtocolMapper
import org.keycloak.representations.AccessToken
import org.keycloak.representations.IDToken
import java.util.ServiceLoader

class CibaActorProtocolMapperTest {

    private val mapper = CibaActorProtocolMapper()
    private val userSession = mockk<UserSessionModel>()
    private val keycloakSession = mockk<KeycloakSession> {
        every { getAttribute(any()) } returns null
        every { context.client.getAttribute(any()) } returns null
    }
    private val mappingModel = ProtocolMapperModel().apply {
        config = mapOf("access.token.claim" to "true", "id.token.claim" to "true")
    }

    @Test
    fun `transformIDToken adds the agent as actor`() {
        // given
        every { userSession.getNote(CibaActorProtocolMapper.AGENT_ID_NOTE) } returns "an-agent-id"
        every { userSession.getNote(CibaActorProtocolMapper.AGENT_USERNAME_NOTE) } returns "max.mustermann.agent"

        // when
        val token = mapper.transformIDToken(IDToken(), mappingModel, keycloakSession, userSession, mockk<ClientSessionContext>())

        // then
        token.otherClaims[CibaActorProtocolMapper.CLAIM] shouldBe
            mapOf("sub" to "an-agent-id", "preferred_username" to "max.mustermann.agent")
    }

    @Test
    fun `transformAccessToken adds the agent as actor`() {
        // given
        every { userSession.getNote(CibaActorProtocolMapper.AGENT_ID_NOTE) } returns "an-agent-id"
        every { userSession.getNote(CibaActorProtocolMapper.AGENT_USERNAME_NOTE) } returns "max.mustermann.agent"

        // when
        val token = mapper.transformAccessToken(AccessToken(), mappingModel, keycloakSession, userSession, mockk<ClientSessionContext>())

        // then
        token.otherClaims[CibaActorProtocolMapper.CLAIM] shouldBe
            mapOf("sub" to "an-agent-id", "preferred_username" to "max.mustermann.agent")
    }

    @Test
    fun `transformIDToken adds no claim without an agent`() {
        // given
        every { userSession.getNote(CibaActorProtocolMapper.AGENT_ID_NOTE) } returns null

        // when
        val token = mapper.transformIDToken(IDToken(), mappingModel, keycloakSession, userSession, mockk<ClientSessionContext>())

        // then
        token.otherClaims shouldNotContainKey CibaActorProtocolMapper.CLAIM
    }

    @Test
    fun `mapper is registered via ServiceLoader`() {
        // when
        // types only: some providers of keycloak-services cannot be instantiated in a unit test
        val types = ServiceLoader
            .load(ProtocolMapper::class.java)
            .stream()
            .map { it.type() }
            .toList()

        // then
        types shouldContain CibaActorProtocolMapper::class.java
    }
}
