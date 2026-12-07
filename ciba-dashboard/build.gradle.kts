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
    implementation(platform(org.springframework.boot.gradle.plugin.SpringBootPlugin.BOM_COORDINATES))
    implementation(libs.spring.boot.starter.webmvc)
    implementation(libs.spring.boot.starter.actuator)
    implementation(libs.kotlin.reflect)

    runtimeOnly(libs.micrometer.registry.prometheus)

    testImplementation(libs.spring.boot.starter.webmvc.test)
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

tasks.withType<Test>().configureEach {
    useJUnitPlatform()
}

val frontendDir = layout.projectDirectory.dir("frontend")

// -PskipFrontendBuild packs an existing frontend/build without running pnpm (used by the Dockerfile).
val skipFrontendBuild = providers.gradleProperty("skipFrontendBuild").isPresent

val frontendInstall by tasks.registering(Exec::class) {
    workingDir = frontendDir.asFile
    commandLine("pnpm", "install", "--frozen-lockfile")
    inputs.files(frontendDir.file("package.json"), frontendDir.file("pnpm-lock.yaml"))
    outputs.dir(frontendDir.dir("node_modules"))
    onlyIf { !skipFrontendBuild }
}

val frontendBuild by tasks.registering(Exec::class) {
    dependsOn(frontendInstall)
    workingDir = frontendDir.asFile
    commandLine("pnpm", "build")
    inputs.dir(frontendDir.dir("src"))
    inputs.files(frontendDir.file("vite.config.ts"), frontendDir.file("tsconfig.json"))
    outputs.dir(frontendDir.dir("build"))
    onlyIf { !skipFrontendBuild }
}

tasks.processResources {
    dependsOn(frontendBuild)
    from(frontendDir.dir("build")) {
        into("static")
    }
}
