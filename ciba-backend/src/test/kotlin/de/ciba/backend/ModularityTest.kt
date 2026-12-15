package de.ciba.backend

import org.junit.jupiter.api.Test
import org.springframework.modulith.core.ApplicationModules
import org.springframework.modulith.docs.Documenter

class ModularityTest {
    private val modules = ApplicationModules.of(Bootstrap::class.java)

    @Test
    fun `modules keep their boundaries`() {
        // when / then
        modules.verify()
    }

    @Test
    fun `module documentation is written`() {
        // when / then
        Documenter(modules).writeDocumentation()
    }
}
