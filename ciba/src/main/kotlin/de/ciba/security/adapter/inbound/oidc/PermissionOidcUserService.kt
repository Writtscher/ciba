package de.ciba.security.adapter.inbound.oidc

import de.ciba.security.application.port.inbound.GetPermissionsUseCase
import de.ciba.security.domain.PermissionLookupException
import io.github.oshai.kotlinlogging.KotlinLogging
import org.springframework.security.core.authority.SimpleGrantedAuthority
import org.springframework.security.oauth2.client.oidc.userinfo.OidcUserRequest
import org.springframework.security.oauth2.client.userinfo.OAuth2UserService
import org.springframework.security.oauth2.core.OAuth2AuthenticationException
import org.springframework.security.oauth2.core.OAuth2Error
import org.springframework.security.oauth2.core.oidc.user.DefaultOidcUser
import org.springframework.security.oauth2.core.oidc.user.OidcUser

/**
 * Loads the OIDC user after the Keycloak login and replaces its authorities with `ROLE_USER` and
 * the permissions of the user, looked up by the `sub` claim. The authorities are stored with the
 * session, so they are read once per login. If the lookup fails, the login fails.
 */
class PermissionOidcUserService(
    private val delegate: OAuth2UserService<OidcUserRequest, OidcUser>,
    private val getPermissionsUseCase: GetPermissionsUseCase,
) : OAuth2UserService<OidcUserRequest, OidcUser> {
    override fun loadUser(userRequest: OidcUserRequest): OidcUser {
        val user = checkNotNull(delegate.loadUser(userRequest)) { "No OIDC user loaded" }
        val userId = checkNotNull(user.subject) { "ID token without sub claim" }
        val permissions = try {
            getPermissionsUseCase.getPermissions(userId)
        } catch (e: PermissionLookupException) {
            log.warn(e) { "Permission lookup failed on login" }
            throw OAuth2AuthenticationException(OAuth2Error(PERMISSION_LOOKUP_FAILED), e)
        }
        val authorities = listOf(ROLE_USER) + permissions.permissions
        return DefaultOidcUser(authorities.map(::SimpleGrantedAuthority), user.idToken, user.userInfo)
    }

    companion object {
        const val PERMISSION_LOOKUP_FAILED = "permission_lookup_failed"
        const val ROLE_USER = "ROLE_USER"
        private val log = KotlinLogging.logger {}
    }
}
