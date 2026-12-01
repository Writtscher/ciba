package de.congstar.ciba.keycloak.authenticator

import de.congstar.ciba.keycloak.mapper.CibaActorProtocolMapper
import de.congstar.ciba.keycloak.request.CibaRequest
import de.congstar.ciba.keycloak.request.CibaRequestStatus
import de.congstar.ciba.keycloak.request.CibaRequestStore
import de.congstar.ciba.keycloak.request.SingleUseObjectCibaRequestStore
import jakarta.ws.rs.core.Response
import org.keycloak.authentication.AuthenticationFlowContext
import org.keycloak.authentication.AuthenticationFlowError
import org.keycloak.authentication.Authenticator
import org.keycloak.models.GroupModel
import org.keycloak.models.KeycloakSession
import org.keycloak.models.RealmModel
import org.keycloak.models.UserModel
import org.keycloak.models.utils.KeycloakModelUtils

/**
 * Lets members of the configured group (agents) log in only as a customer, never as themselves:
 * the agent enters the customer's username, which creates a [CibaRequest]. The waiting page
 * checks the request until the customer approves it; then the flow continues as the customer, and
 * the agent is kept in user session notes for the claim `act` ([CibaActorProtocolMapper]).
 * Every other user, and every user while no group is configured, passes the step unchanged.
 */
class CibaAuthenticator(
    private val findGroupByPath: (KeycloakSession, RealmModel, String) -> GroupModel? = KeycloakModelUtils::findGroupByPath,
    private val requestStore: (KeycloakSession) -> CibaRequestStore = { SingleUseObjectCibaRequestStore(it.singleUseObjects()) },
) : Authenticator {

    override fun authenticate(context: AuthenticationFlowContext) {
        val agentGroup = findAgentGroup(context)
        if (agentGroup == null || !context.user.isMemberOf(agentGroup)) {
            context.success()
            return
        }

        val requestId = context.authenticationSession.getAuthNote(REQUEST_ID_NOTE)
        if (requestId == null) {
            context.challenge(context.form().createForm(TEMPLATE))
            return
        }
        checkRequest(context, requestId)
    }

    override fun action(context: AuthenticationFlowContext) {
        val requestId = context.authenticationSession.getAuthNote(REQUEST_ID_NOTE)
        if (requestId != null) {
            checkRequest(context, requestId)
            return
        }

        val username = context.httpRequest.decodedFormParameters.getFirst(USERNAME_PARAM)?.trim()
        val customer = username
            ?.takeIf { it.isNotBlank() }
            ?.let { context.session.users().getUserByUsername(context.realm, it) }
        val agentGroup = findAgentGroup(context)
        if (customer == null || (agentGroup != null && customer.isMemberOf(agentGroup))) {
            context.challenge(
                context
                    .form()
                    .setAttribute(ERROR_ATTRIBUTE, "Kein Kunde mit diesem Benutzernamen gefunden.")
                    .createForm(TEMPLATE),
            )
            return
        }

        val request = requestStore(context.session).create(
            agentUsername = context.user.username,
            customerUserId = customer.id,
            customerUsername = customer.username,
            lifespanSeconds = lifespanSeconds(context),
        )
        context.authenticationSession.setAuthNote(REQUEST_ID_NOTE, request.id)
        context.challenge(waitingPage(context, request))
    }

    override fun requiresUser(): Boolean = true

    override fun configuredFor(session: KeycloakSession, realm: RealmModel, user: UserModel): Boolean = true

    override fun setRequiredActions(session: KeycloakSession, realm: RealmModel, user: UserModel) = Unit

    override fun close() = Unit

    companion object {
        const val GROUP_CONFIG_KEY = "ciba.group"
        const val LIFESPAN_CONFIG_KEY = "ciba.lifespan"
        const val DEFAULT_LIFESPAN_SECONDS = 300L
        const val TEMPLATE = "ciba-authenticator.ftl"
        const val WAITING_TEMPLATE = "ciba-waiting.ftl"
        const val USERNAME_PARAM = "username"
        const val ERROR_ATTRIBUTE = "cibaError"
        const val CUSTOMER_ATTRIBUTE = "cibaCustomerUsername"
        const val REQUEST_ID_NOTE = "ciba.request.id"
        const val DENIED_MESSAGE = "Der Kunde hat die Anmeldung abgelehnt oder die Anfrage ist abgelaufen."
    }

    private fun checkRequest(context: AuthenticationFlowContext, requestId: String) {
        val store = requestStore(context.session)
        val request = store.get(requestId)
        if (request?.status == CibaRequestStatus.PENDING) {
            context.challenge(waitingPage(context, request))
            return
        }

        context.authenticationSession.removeAuthNote(REQUEST_ID_NOTE)
        store.remove(requestId)
        val customer = request
            ?.takeIf { it.status == CibaRequestStatus.APPROVED }
            ?.let { context.session.users().getUserById(context.realm, it.customerUserId) }
        if (customer == null) {
            context.failure(
                AuthenticationFlowError.ACCESS_DENIED,
                context
                    .form()
                    .setError(DENIED_MESSAGE)
                    .createErrorPage(Response.Status.FORBIDDEN),
            )
            return
        }

        val agent = context.user
        context.authenticationSession.setUserSessionNote(CibaActorProtocolMapper.AGENT_ID_NOTE, agent.id)
        context.authenticationSession.setUserSessionNote(CibaActorProtocolMapper.AGENT_USERNAME_NOTE, agent.username)
        context.clearUser()
        context.setUser(customer)
        context.success()
    }

    private fun waitingPage(context: AuthenticationFlowContext, request: CibaRequest) =
        context
            .form()
            .setAttribute(CUSTOMER_ATTRIBUTE, request.customerUsername)
            .createForm(WAITING_TEMPLATE)

    private fun lifespanSeconds(context: AuthenticationFlowContext): Long =
        context
            .authenticatorConfig
            ?.config
            ?.get(LIFESPAN_CONFIG_KEY)
            ?.toLongOrNull()
            ?.takeIf { it > 0 }
            ?: DEFAULT_LIFESPAN_SECONDS

    private fun findAgentGroup(context: AuthenticationFlowContext): GroupModel? {
        val groupPath = context
            .authenticatorConfig
            ?.config
            ?.get(GROUP_CONFIG_KEY)
            ?.takeIf { it.isNotBlank() }
            ?: return null
        return findGroupByPath(context.session, context.realm, groupPath)
    }
}
