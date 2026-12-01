package de.congstar.ciba.keycloak.request

import io.kotest.matchers.collections.shouldContainExactly
import org.junit.jupiter.api.Test
import org.keycloak.services.resource.RealmResourceProviderFactory
import java.util.ServiceLoader

class CibaRequestResourceProviderFactoryTest {

    @Test
    fun `factory is registered via ServiceLoader`() {
        // when
        val ids = ServiceLoader
            .load(RealmResourceProviderFactory::class.java)
            .map { it.id }

        // then
        ids shouldContainExactly listOf(CibaRequestResourceProviderFactory.PROVIDER_ID)
    }
}
