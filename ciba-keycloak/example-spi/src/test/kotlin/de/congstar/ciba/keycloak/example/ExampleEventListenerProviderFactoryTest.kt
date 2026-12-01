package de.congstar.ciba.keycloak.example

import io.kotest.core.spec.style.FunSpec
import io.kotest.matchers.shouldBe
import org.keycloak.events.EventListenerProviderFactory
import java.util.ServiceLoader

class ExampleEventListenerProviderFactoryTest : FunSpec({

    test("factory is registered via ServiceLoader with its provider id") {
        val ids = ServiceLoader.load(EventListenerProviderFactory::class.java).map { it.id }

        ids shouldBe listOf(ExampleEventListenerProviderFactory.PROVIDER_ID)
    }
})
