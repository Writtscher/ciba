package de.congstar.ciba.keycloak.authenticator

import io.mockk.every
import io.mockk.just
import io.mockk.mockk
import io.mockk.Runs
import io.mockk.verify
import jakarta.ws.rs.core.Response
import org.junit.jupiter.api.BeforeEach
import org.junit.jupiter.api.Test
import org.junit.jupiter.params.ParameterizedTest
import org.junit.jupiter.params.provider.NullSource
import org.junit.jupiter.params.provider.ValueSource
import org.keycloak.authentication.AuthenticationFlowContext
import org.keycloak.forms.login.LoginFormsProvider
import org.keycloak.models.AuthenticatorConfigModel
import org.keycloak.models.GroupModel
import org.keycloak.models.KeycloakSession
import org.keycloak.models.RealmModel
import org.keycloak.models.UserModel

class CibaAuthenticatorTest {

    private val config = mockk<AuthenticatorConfigModel>()
    private val context = mockk<AuthenticationFlowContext>()
    private val form = mockk<LoginFormsProvider>()
    private val group = mockk<GroupModel>()
    private val realm = mockk<RealmModel>()
    private val response = mockk<Response>()
    private val session = mockk<KeycloakSession>()
    private val user = mockk<UserModel>()
    private val groupsByPath = mutableMapOf<String, GroupModel>(GROUP_PATH to group)
    private val authenticator = CibaAuthenticator { lookupSession, lookupRealm, path ->
        groupsByPath[path].takeIf { lookupSession === session && lookupRealm === realm }
    }

    @BeforeEach
    fun setUp() {
        every { context.authenticatorConfig } returns config
        every { config.config } returns mapOf(CibaAuthenticator.GROUP_CONFIG_KEY to GROUP_PATH)
        every { context.session } returns session
        every { context.realm } returns realm
        every { context.user } returns user
        every { user.isMemberOf(group) } returns true
        every { context.form() } returns form
        every { form.createForm(CibaAuthenticator.TEMPLATE) } returns response
        every { context.challenge(response) } just Runs
        every { context.success() } just Runs
    }

    @Test
    fun `authenticate shows the CIBA page to a group member`() {
        // when
        authenticator.authenticate(context)

        // then
        verify { context.challenge(response) }
        verify(exactly = 0) { context.success() }
    }

    @Test
    fun `authenticate lets a user outside the group pass`() {
        // given
        every { user.isMemberOf(group) } returns false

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
    fun `action completes the step`() {
        // when
        authenticator.action(context)

        // then
        verify { context.success() }
    }

    private companion object {
        const val GROUP_PATH = "/ciba"
    }
}
