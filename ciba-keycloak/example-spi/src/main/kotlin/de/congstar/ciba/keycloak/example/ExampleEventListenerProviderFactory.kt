package de.congstar.ciba.keycloak.example

import org.keycloak.Config
import org.keycloak.events.EventListenerProvider
import org.keycloak.events.EventListenerProviderFactory
import org.keycloak.models.KeycloakSession
import org.keycloak.models.KeycloakSessionFactory

class ExampleEventListenerProviderFactory : EventListenerProviderFactory {

    override fun create(session: KeycloakSession): EventListenerProvider = ExampleEventListenerProvider()

    override fun init(config: Config.Scope) = Unit

    override fun postInit(factory: KeycloakSessionFactory) = Unit

    override fun close() = Unit

    override fun getId(): String = PROVIDER_ID

    companion object {
        const val PROVIDER_ID = "ciba-example-event-listener"
    }
}
