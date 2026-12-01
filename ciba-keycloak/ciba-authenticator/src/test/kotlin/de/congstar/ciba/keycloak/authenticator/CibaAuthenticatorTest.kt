package de.congstar.ciba.keycloak.authenticator

import de.congstar.ciba.keycloak.mapper.CibaActorProtocolMapper
import de.congstar.ciba.keycloak.request.CibaRequest
import de.congstar.ciba.keycloak.request.CibaRequestStatus
import de.congstar.ciba.keycloak.request.CibaRequestStore
import io.mockk.Runs
import io.mockk.every
import io.mockk.just
import io.mockk.mockk
import io.mockk.verify
import io.mockk.verifyOrder
import jakarta.ws.rs.core.MultivaluedHashMap
import jakarta.ws.rs.core.Response
import org.junit.jupiter.api.BeforeEach
import org.junit.jupiter.api.Test
import org.junit.jupiter.params.ParameterizedTest
import org.junit.jupiter.params.provider.NullSource
import org.junit.jupiter.params.provider.ValueSource
import org.keycloak.authentication.AuthenticationFlowContext
import org.keycloak.authentication.AuthenticationFlowError
import org.keycloak.forms.login.LoginFormsProvider
import org.keycloak.http.HttpRequest
import org.keycloak.models.AuthenticatorConfigModel
import org.keycloak.models.GroupModel
import org.keycloak.models.KeycloakSession
import org.keycloak.models.RealmModel
import org.keycloak.models.UserModel
import org.keycloak.models.UserProvider
import org.keycloak.sessions.AuthenticationSessionModel

class CibaAuthenticatorTest {

    private val authSession = mockk<AuthenticationSessionModel>(relaxed = true)
    private val config = mockk<AuthenticatorConfigModel>()
    private val context = mockk<AuthenticationFlowContext>(relaxed = true)
    private val customer = mockk<UserModel>()
    private val form = mockk<LoginFormsProvider>()
    private val formParameters = MultivaluedHashMap<String, String>()
    private val group = mockk<GroupModel>()
    private val httpRequest = mockk<HttpRequest>()
    private val realm = mockk<RealmModel>()
    private val response = mockk<Response>()
    private val waitingResponse = mockk<Response>()
    private val deniedResponse = mockk<Response>()
    private val session = mockk<KeycloakSession>()
    private val store = mockk<CibaRequestStore>(relaxed = true)
    private val agent = mockk<UserModel>()
    private val users = mockk<UserProvider>()
    private val groupsByPath = mutableMapOf<String, GroupModel>(GROUP_PATH to group)
    private val authenticator = CibaAuthenticator(
        findGroupByPath = { lookupSession, lookupRealm, path ->
            groupsByPath[path].takeIf { lookupSession === session && lookupRealm === realm }
        },
        requestStore = { store },
    )

    @BeforeEach
    fun setUp() {
        every { context.authenticatorConfig } returns config
        every { config.config } returns mapOf(CibaAuthenticator.GROUP_CONFIG_KEY to GROUP_PATH)
        every { context.session } returns session
        every { context.realm } returns realm
        every { context.user } returns agent
        every { context.authenticationSession } returns authSession
        every { context.httpRequest } returns httpRequest
        every { httpRequest.decodedFormParameters } returns formParameters
        every { authSession.getAuthNote(CibaAuthenticator.REQUEST_ID_NOTE) } returns null
        every { session.users() } returns users
        every { agent.isMemberOf(group) } returns true
        every { agent.username } returns "max.mustermann.agent"
        every { agent.id } returns "an-agent-id"
        every { customer.isMemberOf(group) } returns false
        every { customer.id } returns CUSTOMER_ID
        every { customer.username } returns CUSTOMER_USERNAME
        every { users.getUserByUsername(realm, CUSTOMER_USERNAME) } returns customer
        every { users.getUserById(realm, CUSTOMER_ID) } returns customer
        every { context.form() } returns form
        every { form.setAttribute(any(), any()) } returns form
        every { form.createForm(CibaAuthenticator.TEMPLATE) } returns response
        every { form.createForm(CibaAuthenticator.WAITING_TEMPLATE) } returns waitingResponse
        every { form.setError(CibaAuthenticator.DENIED_MESSAGE) } returns form
        every { form.createErrorPage(Response.Status.FORBIDDEN) } returns deniedResponse
        every { context.challenge(any()) } just Runs
        every { context.success() } just Runs
    }

    @Test
    fun `authenticate shows the username form to an agent`() {
        // when
        authenticator.authenticate(context)

        // then
        verify { context.challenge(response) }
        verify(exactly = 0) { context.success() }
    }

    @Test
    fun `authenticate lets a user outside the group pass`() {
        // given
        every { agent.isMemberOf(group) } returns false

        // when
        authenticator.authenticate(context)

        // then
        verify { context.success() }
        verify(exactly = 0) { context.challenge(any()) }
    }

    @Test
    fun `authenticate lets the user pass when the configured group does not exist`() {
        // given
        groupsByPath.clear()

        // when
        authenticator.authenticate(context)

        // then
        verify { context.success() }
        verify(exactly = 0) { context.challenge(any()) }
    }

    @ParameterizedTest
    @NullSource
    @ValueSource(strings = ["", " "])
    fun `authenticate lets the user pass when no group is configured`(groupPath: String?) {
        // given
        every { config.config } returns mapOf(CibaAuthenticator.GROUP_CONFIG_KEY to groupPath)

        // when
        authenticator.authenticate(context)

        // then
        verify { context.success() }
        verify(exactly = 0) { context.challenge(any()) }
    }

    @Test
    fun `authenticate lets the user pass when the step has no config`() {
        // given
        every { context.authenticatorConfig } returns null

        // when
        authenticator.authenticate(context)

        // then
        verify { context.success() }
        verify(exactly = 0) { context.challenge(any()) }
    }

    @Test
    fun `authenticate shows the waiting page while the request is pending`() {
        // given
        every { authSession.getAuthNote(CibaAuthenticator.REQUEST_ID_NOTE) } returns REQUEST_ID
        every { store.get(REQUEST_ID) } returns request(CibaRequestStatus.PENDING)

        // when
        authenticator.authenticate(context)

        // then
        verify { context.challenge(waitingResponse) }
        verify(exactly = 0) { context.success() }
    }

    @Test
    fun `action creates a request for the customer and shows the waiting page`() {
        // given
        formParameters.add(CibaAuthenticator.USERNAME_PARAM, " $CUSTOMER_USERNAME ")
        every { store.create("max.mustermann.agent", CUSTOMER_ID, CUSTOMER_USERNAME, 300) } returns
            request(CibaRequestStatus.PENDING)

        // when
        authenticator.action(context)

        // then
        verify { authSession.setAuthNote(CibaAuthenticator.REQUEST_ID_NOTE, REQUEST_ID) }
        verify { form.setAttribute(CibaAuthenticator.CUSTOMER_ATTRIBUTE, CUSTOMER_USERNAME) }
        verify { context.challenge(waitingResponse) }
    }

    @Test
    fun `action uses the configured lifespan for the request`() {
        // given
        formParameters.add(CibaAuthenticator.USERNAME_PARAM, CUSTOMER_USERNAME)
        every { config.config } returns mapOf(
            CibaAuthenticator.GROUP_CONFIG_KEY to GROUP_PATH,
            CibaAuthenticator.LIFESPAN_CONFIG_KEY to "60",
        )
        every { store.create(any(), any(), any(), 60) } returns request(CibaRequestStatus.PENDING)

        // when
        authenticator.action(context)

        // then
        verify { store.create("max.mustermann.agent", CUSTOMER_ID, CUSTOMER_USERNAME, 60) }
    }

    @ParameterizedTest
    @ValueSource(strings = ["", "unknown"])
    fun `action shows an error when no customer has the username`(username: String) {
        // given
        formParameters.add(CibaAuthenticator.USERNAME_PARAM, username)
        every { users.getUserByUsername(realm, "unknown") } returns null

        // when
        authenticator.action(context)

        // then
        verify { form.setAttribute(CibaAuthenticator.ERROR_ATTRIBUTE, any()) }
        verify { context.challenge(response) }
        verify(exactly = 0) { store.create(any(), any(), any(), any()) }
    }

    @Test
    fun `action shows an error when the username belongs to another agent`() {
        // given
        formParameters.add(CibaAuthenticator.USERNAME_PARAM, CUSTOMER_USERNAME)
        every { customer.isMemberOf(group) } returns true

        // when
        authenticator.action(context)

        // then
        verify { context.challenge(response) }
        verify(exactly = 0) { store.create(any(), any(), any(), any()) }
    }

    @Test
    fun `action logs the agent in as the customer once the customer approved`() {
        // given
        every { authSession.getAuthNote(CibaAuthenticator.REQUEST_ID_NOTE) } returns REQUEST_ID
        every { store.get(REQUEST_ID) } returns request(CibaRequestStatus.APPROVED)

        // when
        authenticator.action(context)

        // then
        verify { authSession.setUserSessionNote(CibaActorProtocolMapper.AGENT_ID_NOTE, "an-agent-id") }
        verify { authSession.setUserSessionNote(CibaActorProtocolMapper.AGENT_USERNAME_NOTE, "max.mustermann.agent") }
        verifyOrder {
            context.clearUser()
            context.setUser(customer)
            context.success()
        }
        verify { authSession.removeAuthNote(CibaAuthenticator.REQUEST_ID_NOTE) }
        verify { store.remove(REQUEST_ID) }
    }

    @Test
    fun `action keeps the agent waiting while the request is pending`() {
        // given
        every { authSession.getAuthNote(CibaAuthenticator.REQUEST_ID_NOTE) } returns REQUEST_ID
        every { store.get(REQUEST_ID) } returns request(CibaRequestStatus.PENDING)

        // when
        authenticator.action(context)

        // then
        verify { context.challenge(waitingResponse) }
        verify(exactly = 0) { context.success() }
    }

    @Test
    fun `action denies access when the customer denied the request`() {
        // given
        every { authSession.getAuthNote(CibaAuthenticator.REQUEST_ID_NOTE) } returns REQUEST_ID
        every { store.get(REQUEST_ID) } returns request(CibaRequestStatus.DENIED)

        // when
        authenticator.action(context)

        // then
        verify { context.failure(AuthenticationFlowError.ACCESS_DENIED, deniedResponse) }
        verify(exactly = 0) { authSession.setUserSessionNote(any(), any()) }
        verify { authSession.removeAuthNote(CibaAuthenticator.REQUEST_ID_NOTE) }
        verify(exactly = 0) { context.setUser(any()) }
        verify(exactly = 0) { context.success() }
    }

    @Test
    fun `action denies access when the request expired`() {
        // given
        every { authSession.getAuthNote(CibaAuthenticator.REQUEST_ID_NOTE) } returns REQUEST_ID
        every { store.get(REQUEST_ID) } returns null

        // when
        authenticator.action(context)

        // then
        verify { context.failure(AuthenticationFlowError.ACCESS_DENIED, deniedResponse) }
        verify(exactly = 0) { context.success() }
    }

    private fun request(status: CibaRequestStatus) =
        CibaRequest(
            id = REQUEST_ID,
            agentUsername = "max.mustermann.agent",
            customerUserId = CUSTOMER_ID,
            customerUsername = CUSTOMER_USERNAME,
            status = status,
            createdAt = 1_000,
            expiresAt = 301_000,
        )

    private companion object {
        const val GROUP_PATH = "/ciba"
        const val REQUEST_ID = "a-request-id"
        const val CUSTOMER_ID = "a-customer-id"
        const val CUSTOMER_USERNAME = "max.mustermann"
    }
}
