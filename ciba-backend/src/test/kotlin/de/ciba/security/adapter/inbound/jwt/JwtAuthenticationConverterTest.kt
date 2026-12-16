package de.ciba.security.adapter.inbound.jwt

import de.ciba.security.application.port.inbound.GetPermissionsUseCase
import de.ciba.security.domain.PermissionLookupException
import de.ciba.security.domain.Permissions
import io.kotest.assertions.throwables.shouldThrow
import io.kotest.matchers.collections.shouldContainExactly
import io.kotest.matchers.shouldBe
import io.kotest.matchers.types.shouldBeInstanceOf
import io.mockk.every
import io.mockk.mockk
import org.junit.jupiter.api.BeforeEach
import org.junit.jupiter.api.Test
import org.junit.jupiter.params.ParameterizedTest
import org.junit.jupiter.params.provider.CsvSource
import org.springframework.security.authentication.AuthenticationServiceException
import org.springframework.security.oauth2.jwt.Jwt
import org.springframework.security.oauth2.server.resource.authentication.JwtAuthenticationToken

class JwtAuthenticationConverterTest {
    private val getPermissionsUseCase = mockk<GetPermissionsUseCase>()
    private val converter = JwtAuthenticationConverter(getPermissionsUseCase)

    @BeforeEach
    fun setUp() {
        every {
            getPermissionsUseCase.getPermissions(USER_ID)
        } returns Permissions(listOf("users:read", "users:write"), USER_ID)
    }

    @Test
    fun `convert sets the user role and the permissions of the user as authorities`() {
        // given
        val jwt = buildJwt()

        // when
        val authentication = converter.convert(jwt)

        // then
        authentication.shouldBeInstanceOf<JwtAuthenticationToken>()
        authentication.authorities.map { it.authority } shouldContainExactly
            listOf(JwtAuthenticationConverter.ROLE_USER, "users:read", "users:write")
        authentication.token shouldBe jwt
        authentication.name shouldBe USER_ID
    }

    @Test
    fun `convert rejects the request if the permissions cannot be read`() {
        // given
        every {
            getPermissionsUseCase.getPermissions(USER_ID)
        } throws PermissionLookupException("down")

        // when
        val exception = shouldThrow<AuthenticationServiceException> { converter.convert(buildJwt()) }

        // then
        exception.message shouldBe "Permission lookup failed for user: [$USER_ID]"
    }

    private fun buildJwt(role: String? = null): Jwt =
        Jwt
            .withTokenValue("token")
            .header("alg", "RS256")
            .subject(USER_ID)
            .claims { claims -> role?.let { claims["role"] = it } }
            .build()

    private companion object {
        const val USER_ID = "6f1c2a3e"
    }
}
