plugins {
    base
}

// Every SPI JAR and every runtime dependency exactly once: Gradle resolves all subprojects
// together, so a library that several SPIs use ends up in one version in providers/.
repositories {
    mavenCentral()
}

val providers = configurations.dependencyScope("providers") {
    // Keycloak ships both (lib/lib/main); a second copy in providers/ would shadow its classes.
    exclude(group = "org.bouncycastle")
    exclude(group = "org.jspecify")
}

val providerClasspath = configurations.resolvable("providerClasspath") {
    extendsFrom(providers.get())
    attributes {
        attribute(Usage.USAGE_ATTRIBUTE, objects.named(Usage.JAVA_RUNTIME))
        attribute(Category.CATEGORY_ATTRIBUTE, objects.named(Category.LIBRARY))
        attribute(LibraryElements.LIBRARY_ELEMENTS_ATTRIBUTE, objects.named(LibraryElements.JAR))
    }
}

dependencies {
    subprojects.forEach { add(providers.name, project(it.path)) }
}

val providerJars = tasks.register<Sync>("providerJars") {
    from(providerClasspath)
    into(layout.buildDirectory.dir("providers"))
}

tasks.assemble {
    dependsOn(providerJars)
}
