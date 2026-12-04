package de.congstar.ciba.keycloak.request

import org.keycloak.Config
import org.keycloak.models.KeycloakSession
import org.keycloak.models.KeycloakSessionFactory
import org.keycloak.services.managers.AppAuthManager
import org.keycloak.services.resource.RealmResourceProvider
import org.keycloak.services.resource.RealmResourceProviderFactory

/** Serves [CibaRequestResource] under `/realms/{realm}/ciba`. */
class CibaRequestResourceProviderFactory : RealmResourceProviderFactory {
    override fun create(session: KeycloakSession): RealmResourceProvider =
        object : RealmResourceProvider {
            override fun getResource(): Any =
                CibaRequestResource(
                    authenticate = { AppAuthManager.BearerTokenAuthenticator(session).authenticate()?.user },
                    store = SingleUseObjectCibaRequestStore(session.singleUseObjects()),
                )

            override fun close() = Unit
        }

    override fun init(config: Config.Scope) = Unit

    override fun postInit(factory: KeycloakSessionFactory) = Unit

    override fun close() = Unit

    override fun getId(): String = PROVIDER_ID

    companion object {
        const val PROVIDER_ID = "ciba"
    }
}
