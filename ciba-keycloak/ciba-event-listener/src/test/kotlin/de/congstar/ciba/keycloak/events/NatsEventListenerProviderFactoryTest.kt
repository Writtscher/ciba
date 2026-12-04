package de.congstar.ciba.keycloak.events

import io.kotest.matchers.collections.shouldContain
import org.junit.jupiter.api.Test
import org.keycloak.events.EventListenerProviderFactory
import java.util.ServiceLoader

class NatsEventListenerProviderFactoryTest {

    @Test
    fun `factory is registered via ServiceLoader`() {
        // when
        val ids = ServiceLoader
            .load(EventListenerProviderFactory::class.java)
            .map { it.id }

        // then
        ids shouldContain NatsEventListenerProviderFactory.PROVIDER_ID
    }
}
