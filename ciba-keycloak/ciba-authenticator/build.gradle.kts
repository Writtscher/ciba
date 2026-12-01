plugins {
    id("keycloak-spi")
}

dependencies {
    compileOnly(libs.bundles.keycloak)
    compileOnly(libs.keycloak.services)

    testImplementation(libs.bundles.keycloak)
    testImplementation(libs.keycloak.services)
    testImplementation(platform(libs.junit.bom))
    testImplementation(libs.junit.jupiter)
    testImplementation(libs.kotest.assertions.core)
    testImplementation(libs.mockk)
    testRuntimeOnly(libs.junit.platform.launcher)
    testRuntimeOnly(libs.resteasy.core)
}
