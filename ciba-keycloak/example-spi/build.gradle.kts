plugins {
    id("keycloak-spi")
}

dependencies {
    compileOnly(libs.bundles.keycloak)

    testImplementation(libs.bundles.keycloak)
    testImplementation(libs.kotest.runner.junit5)
}
