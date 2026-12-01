package de.congstar.ciba.keycloak.authenticator

import org.keycloak.Config
import org.keycloak.authentication.Authenticator
import org.keycloak.authentication.AuthenticatorFactory
import org.keycloak.models.AuthenticationExecutionModel.Requirement
import org.keycloak.models.KeycloakSession
import org.keycloak.models.KeycloakSessionFactory
import org.keycloak.provider.ProviderConfigProperty
import org.keycloak.provider.ProviderConfigurationBuilder

class CibaAuthenticatorFactory : AuthenticatorFactory {

    override fun create(session: KeycloakSession): Authenticator = AUTHENTICATOR

    override fun init(config: Config.Scope) = Unit

    override fun postInit(factory: KeycloakSessionFactory) = Unit

    override fun close() = Unit

    override fun getId(): String = PROVIDER_ID

    override fun getDisplayType(): String = "CIBA Authenticator"

    override fun getHelpText(): String = "Shows the CIBA page to users in the configured group; all other users pass."

    override fun getReferenceCategory(): String = "ciba"

    override fun isConfigurable(): Boolean = true

    override fun isUserSetupAllowed(): Boolean = false

    override fun getRequirementChoices(): Array<Requirement> = REQUIREMENT_CHOICES

    override fun getConfigProperties(): List<ProviderConfigProperty> = CONFIG_PROPERTIES

    companion object {
        const val PROVIDER_ID = "ciba-authenticator"

        private val AUTHENTICATOR = CibaAuthenticator()
        private val REQUIREMENT_CHOICES = arrayOf(Requirement.REQUIRED, Requirement.DISABLED)
        private val CONFIG_PROPERTIES = ProviderConfigurationBuilder
            .create()
            .property()
            .name(CibaAuthenticator.GROUP_CONFIG_KEY)
            .label("Group")
            .helpText("Path of the group whose members get the CIBA page, e.g. /ciba.")
            .type(ProviderConfigProperty.GROUP_TYPE)
            .add()
            .build()
    }
}
