package de.ciba.security

import de.ciba.security.application.port.inbound.GetPermissionsUseCase
import de.ciba.security.config.SecurityConfig
import io.mockk.mockk
import org.springframework.boot.test.context.TestConfiguration
import org.springframework.context.annotation.Bean
import org.springframework.context.annotation.Import
import org.springframework.security.oauth2.jwt.JwtDecoder

/** Security of the app for web tests, with a JWT decoder that needs no Keycloak. */
@TestConfiguration
@Import(SecurityConfig::class)
class SecurityTestConfig {
    @Bean
    fun getPermissionsUseCase(): GetPermissionsUseCase = mockk()

    @Bean
    fun jwtDecoder(): JwtDecoder = mockk()
}
