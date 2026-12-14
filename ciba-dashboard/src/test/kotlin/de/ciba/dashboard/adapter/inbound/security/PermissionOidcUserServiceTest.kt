package de.ciba.dashboard.adapter.inbound.security

import de.ciba.dashboard.application.port.inbound.GetPermissionsUseCase
import de.ciba.dashboard.domain.PermissionLookupException
import de.ciba.dashboard.domain.PermissionLookupException.Reason
import de.ciba.dashboard.domain.Permissions
import io.kotest.assertions.throwables.shouldThrow
import io.kotest.matchers.collections.shouldContainExactly
import io.kotest.matchers.shouldBe
import io.mockk.every
import io.mockk.mockk
import org.junit.jupiter.api.BeforeEach
import org.junit.jupiter.api.Test
import org.springframework.security.oauth2.client.oidc.userinfo.OidcUserRequest
import org.springframework.security.oauth2.client.userinfo.OAuth2UserService
import org.springframework.security.oauth2.core.OAuth2AuthenticationException
import org.springframework.security.oauth2.core.oidc.OidcIdToken
import org.springframework.security.oauth2.core.oidc.user.DefaultOidcUser
import org.springframework.security.oauth2.core.oidc.user.OidcUser
import java.time.Instant

class PermissionOidcUserServiceTest {
    private val delegate = mockk<OAuth2UserService<OidcUserRequest, OidcUser>>()
    private val getPermissionsUseCase = mockk<GetPermissionsUseCase>()
    private val userRequest = mockk<OidcUserRequest>()
    private val idToken = OidcIdToken("token", Instant.EPOCH, Instant.MAX, mapOf("sub" to USER_ID))
    private val service = PermissionOidcUserService(delegate, getPermissionsUseCase)

    @BeforeEach
    fun setUp() {
        every { delegate.loadUser(userRequest) } returns DefaultOidcUser(emptyList(), idToken)
    }

    @Test
    fun `loadUser replaces the authorities with the permissions of the user`() {
        // given
        every {
            getPermissionsUseCase.getPermissions(USER_ID)
        } returns Permissions(listOf("users:read", "users:write"), USER_ID)

        // when
        val user = service.loadUser(userRequest)

        // then
        user.authorities.map { it.authority } shouldContainExactly listOf("users:read", "users:write")
        user.idToken shouldBe idToken
    }

    @Test
    fun `loadUser fails the login if the permissions cannot be read`() {
        // given
        every {
            getPermissionsUseCase.getPermissions(USER_ID)
        } throws PermissionLookupException("down", null, Reason.UNAVAILABLE)

        // when
        val exception = shouldThrow<OAuth2AuthenticationException> { service.loadUser(userRequest) }

        // then
        exception.error.errorCode shouldBe PermissionOidcUserService.PERMISSION_LOOKUP_FAILED
    }

    private companion object {
        const val USER_ID = "6f1c2a3e"
    }
}
