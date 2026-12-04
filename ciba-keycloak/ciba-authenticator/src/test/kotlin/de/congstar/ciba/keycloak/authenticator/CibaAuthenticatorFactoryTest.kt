package de.congstar.ciba.keycloak.authenticator

import io.kotest.matchers.collections.shouldContain
import io.kotest.matchers.collections.shouldContainExactly
import io.kotest.matchers.shouldBe
import io.kotest.matchers.types.shouldBeInstanceOf
import io.mockk.mockk
import org.junit.jupiter.api.Test
import org.keycloak.authentication.AuthenticatorFactory
import org.keycloak.models.AuthenticationExecutionModel.Requirement
import org.keycloak.provider.ProviderConfigProperty
import java.util.ServiceLoader

class CibaAuthenticatorFactoryTest {

    private val factory = CibaAuthenticatorFactory()

    @Test
    fun `factory is registered via ServiceLoader`() {
        // when
        val ids = ServiceLoader
            .load(AuthenticatorFactory::class.java)
            .map { it.id }

        // then
        ids shouldContain CibaAuthenticatorFactory.PROVIDER_ID
    }

    @Test
    fun `create returns the CIBA authenticator`() {
        // when
        val authenticator = factory.create(mockk())

        // then
        authenticator.shouldBeInstanceOf<CibaAuthenticator>()
    }

    @Test
    fun `getConfigProperties offers the group and lifespan settings`() {
        // when
        val properties = factory.configProperties

        // then
        properties.map { it.name to it.type } shouldContainExactly
            listOf(
                CibaAuthenticator.GROUP_CONFIG_KEY to ProviderConfigProperty.GROUP_TYPE,
                CibaAuthenticator.LIFESPAN_CONFIG_KEY to ProviderConfigProperty.STRING_TYPE,
            )
    }

    @Test
    fun `getRequirementChoices offers required and disabled`() {
        // when
        val choices = factory.requirementChoices

        // then
        choices.toList() shouldBe listOf(Requirement.REQUIRED, Requirement.DISABLED)
    }
}
