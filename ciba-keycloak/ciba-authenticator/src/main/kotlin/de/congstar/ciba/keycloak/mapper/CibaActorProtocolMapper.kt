package de.congstar.ciba.keycloak.mapper

import org.keycloak.models.ClientSessionContext
import org.keycloak.models.KeycloakSession
import org.keycloak.models.ProtocolMapperModel
import org.keycloak.models.UserSessionModel
import org.keycloak.protocol.oidc.mappers.AbstractOIDCProtocolMapper
import org.keycloak.protocol.oidc.mappers.OIDCAccessTokenMapper
import org.keycloak.protocol.oidc.mappers.OIDCAttributeMapperHelper
import org.keycloak.protocol.oidc.mappers.OIDCIDTokenMapper
import org.keycloak.protocol.oidc.mappers.TokenIntrospectionTokenMapper
import org.keycloak.protocol.oidc.mappers.UserInfoTokenMapper
import org.keycloak.provider.ProviderConfigProperty
import org.keycloak.representations.IDToken

/**
 * Adds the actor claim `act` (RFC 8693) to tokens of a session in which an agent logged in as the
 * customer: `{"sub": <agent user id>, "preferred_username": <agent username>}`. Sessions without an
 * agent get no claim.
 */
class CibaActorProtocolMapper :
    AbstractOIDCProtocolMapper(),
    OIDCAccessTokenMapper,
    OIDCIDTokenMapper,
    UserInfoTokenMapper,
    TokenIntrospectionTokenMapper {

    override fun getId(): String = PROVIDER_ID

    override fun getDisplayType(): String = "CIBA Actor"

    override fun getDisplayCategory(): String = TOKEN_MAPPER_CATEGORY

    override fun getHelpText(): String = "Adds the claim 'act' with the agent who logged in as the customer."

    override fun getConfigProperties(): List<ProviderConfigProperty> = CONFIG_PROPERTIES

    override fun setClaim(
        token: IDToken,
        mappingModel: ProtocolMapperModel,
        userSession: UserSessionModel,
        keycloakSession: KeycloakSession,
        clientSessionCtx: ClientSessionContext,
    ) {
        val agentId = userSession.getNote(AGENT_ID_NOTE) ?: return
        token.otherClaims[CLAIM] = mapOf(
            "sub" to agentId,
            "preferred_username" to userSession.getNote(AGENT_USERNAME_NOTE),
        )
    }

    companion object {
        const val PROVIDER_ID = "ciba-actor-mapper"
        const val CLAIM = "act"
        const val AGENT_ID_NOTE = "ciba.agent.id"
        const val AGENT_USERNAME_NOTE = "ciba.agent.username"

        private val CONFIG_PROPERTIES = mutableListOf<ProviderConfigProperty>().also {
            OIDCAttributeMapperHelper.addIncludeInTokensConfig(it, CibaActorProtocolMapper::class.java)
        }
    }
}
