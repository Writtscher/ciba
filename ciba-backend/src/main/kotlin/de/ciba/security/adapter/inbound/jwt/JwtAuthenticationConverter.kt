package de.ciba.security.adapter.inbound.jwt

import de.ciba.security.application.port.inbound.GetPermissionsUseCase
import de.ciba.security.domain.PermissionLookupException
import io.github.oshai.kotlinlogging.KotlinLogging
import org.springframework.core.convert.converter.Converter
import org.springframework.security.authentication.AbstractAuthenticationToken
import org.springframework.security.authentication.AuthenticationServiceException
import org.springframework.security.core.authority.SimpleGrantedAuthority
import org.springframework.security.oauth2.jwt.Jwt
import org.springframework.security.oauth2.server.resource.authentication.JwtAuthenticationToken

class JwtAuthenticationConverter(
    private val getPermissionsUseCase: GetPermissionsUseCase,
) : Converter<Jwt, AbstractAuthenticationToken> {
    override fun convert(jwt: Jwt): AbstractAuthenticationToken {
        val userId = checkNotNull(jwt.subject) { "Access token without sub claim" }
        val permissions = try {
            getPermissionsUseCase.getPermissions(userId)
        } catch (e: PermissionLookupException) {
            log.warn(e) { "Permission lookup failed" }
            throw AuthenticationServiceException("Permission lookup failed for user: [$userId]", e)
        }
        val authorities = listOf(ROLE_USER) + permissions.permissions
        return JwtAuthenticationToken(jwt, authorities.map(::SimpleGrantedAuthority), userId)
    }

    companion object {
        const val ROLE_USER = "ROLE_USER"
        private val log = KotlinLogging.logger {}
    }
}
