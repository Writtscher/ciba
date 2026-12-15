import org.jetbrains.kotlin.gradle.dsl.JvmTarget

plugins {
    alias(libs.plugins.kotlin.jvm)
    alias(libs.plugins.kotlin.spring)
    alias(libs.plugins.spring.boot)
}

repositories {
    mavenCentral()
}

dependencies {
    implementation(platform(libs.spring.boot.bom))
    implementation(platform(libs.spring.modulith.bom))
    implementation(libs.spring.modulith.starter.core)
    implementation(libs.bundles.spring.web)
    implementation(libs.bundles.spring.data)
    implementation(libs.bundles.kotlin)
    implementation(libs.jnats)

    runtimeOnly(libs.bundles.runtime)

    testImplementation(libs.bundles.spring.test)
    testImplementation(libs.bundles.testcontainers)
    testImplementation(libs.bundles.unit.test)
    testRuntimeOnly(libs.junit.platform.launcher)
}

kotlin {
    compilerOptions {
        jvmTarget.set(JvmTarget.JVM_25)
        freeCompilerArgs.add("-Xjsr305=strict")
    }
}

tasks.withType<JavaCompile>().configureEach {
    options.release.set(25)
}

configurations.testImplementation {
    // mockk replaces Mockito, which spring-boot-starter-test brings
    exclude(group = "org.mockito")
}

tasks.bootJar {
    archiveFileName.set("ciba-backend.jar")
}

tasks.withType<Test>().configureEach {
    useJUnitPlatform()
}
