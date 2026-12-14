import com.github.gradle.node.pnpm.task.PnpmTask
import org.jetbrains.kotlin.gradle.dsl.JvmTarget

plugins {
    alias(libs.plugins.kotlin.jvm)
    alias(libs.plugins.kotlin.spring)
    alias(libs.plugins.spring.boot)
    alias(libs.plugins.node.gradle)
}

val frontendDir = layout.projectDirectory.dir("frontend")

repositories {
    mavenCentral()
}

dependencies {
    implementation(platform(org.springframework.boot.gradle.plugin.SpringBootPlugin.BOM_COORDINATES))
    implementation(platform(libs.grpc.bom))
    implementation(libs.spring.boot.starter.webmvc)
    implementation(libs.spring.boot.starter.security.oauth2.client)
    implementation(libs.spring.boot.starter.session.data.redis)
    implementation(libs.spring.boot.starter.actuator)
    implementation(libs.spring.boot.starter.grpc.client)
    implementation(libs.ciba.protobuf)
    implementation(libs.resilience4j.circuitbreaker)
    implementation(libs.resilience4j.retry)
    implementation(libs.resilience4j.micrometer)
    implementation(libs.kotlin.reflect)
    implementation(libs.kotlin.logging)

    runtimeOnly(libs.micrometer.registry.prometheus)

    testImplementation(libs.spring.boot.starter.webmvc.test)
    testImplementation(libs.spring.boot.starter.security.oauth2.client.test)
    testImplementation(libs.mockk)
    testImplementation(libs.kotest.assertions.core)
    testRuntimeOnly(libs.junit.platform.launcher)
}

node {
    download.set(true)
    version.set("24.23.0")
    pnpmVersion.set("10.15.1")
    nodeProjectDir.set(frontendDir)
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

tasks.withType<Test>().configureEach {
    useJUnitPlatform()
}

tasks.pnpmInstall {
    args.set(listOf("--frozen-lockfile"))
}

val frontendBuild = tasks.register<PnpmTask>("frontendBuild") {
    group = "build"
    description = "Builds frontend resources"
    dependsOn(tasks.pnpmInstall)
    args.set(listOf("build"))
    inputs.dir(frontendDir.dir("src"))
    inputs.files(
        frontendDir.file("index.html"),
        frontendDir.file("vite.config.ts"),
        frontendDir.file("tsconfig.json"),
        frontendDir.file("pnpm-lock.yaml"),
    )
    outputs.dir(frontendDir.dir("build"))
}

val frontendLint = tasks.register<PnpmTask>("frontendLint") {
    group = "verification"
    description = "Checks the frontend with oxfmt and oxlint."
    dependsOn(tasks.pnpmInstall)
    args.set(listOf("lint"))
}

val frontendCheck = tasks.register<PnpmTask>("frontendCheck") {
    group = "verification"
    description = "Type-checks the frontend with tsc."
    dependsOn(tasks.pnpmInstall)
    args.set(listOf("check"))
}

val frontendBrowserInstall = tasks.register<PnpmTask>("frontendBrowserInstall") {
    group = "verification"
    description = "Installs the Chromium that the frontend tests run in."
    dependsOn(tasks.pnpmInstall)
    args.set(listOf("exec", "playwright", "install", "chromium"))
}

val frontendTest = tasks.register<PnpmTask>("frontendTest") {
    group = "verification"
    description = "Runs the frontend tests with Vitest."
    dependsOn(frontendBrowserInstall)
    args.set(listOf("test"))
}

tasks.check {
    dependsOn(frontendLint, frontendCheck, frontendTest)
}

tasks.processResources {
    dependsOn(frontendBuild)
    from(frontendDir.dir("build")) {
        into("static")
    }
}
