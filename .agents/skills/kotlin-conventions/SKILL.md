---
name: kotlin-conventions
description: Use when writing, changing or reviewing Kotlin code in this repository, production code or tests, together with dias-kotlin-conventions; covers dependencies and when to use what Kotlin, the JDK or an installed library already offers.
---

# Kotlin Conventions

Rules for Kotlin in this repository, in addition to the team skill `dias-kotlin-conventions`
(class layout, logging, error handling, …), which still applies. Where both say something,
this skill wins. These rules apply to code you write or change. Do not rewrite existing code
only to follow them.

## Dependencies
- Never add a dependency to the Gradle build (`build.gradle.kts`, `libs.versions.toml`)
  without asking first.
- A small, simple task that needs no extra dependency: write it yourself.
- But never rebuild what the Kotlin standard library, the JDK or a dependency already in the
  build offers; use it.

Before writing a helper, check the Kotlin standard library, the JDK and the dependencies
already in the build (Spring Boot brings many). Examples:
- Collections: `associateBy`, `groupBy`, `partition`, `chunked`, `windowed`, `distinctBy`,
  `sumOf`, `buildList`/`buildMap`, not loops with mutable lists.
- Strings and null: `ifBlank`, `orEmpty`, `substringBefore`, `removePrefix`, `takeIf`,
  `requireNotNull`, `require`, `check`.
- Results and resources: `runCatching`, `use` for `Closeable`.
- JDK: `java.time` for dates and durations, `java.util.UUID`, `java.net.URI`,
  `java.net.http.HttpClient`, `java.util.concurrent` (executors, `CompletableFuture`).
- Spring: `RestClient`, `@ConfigurationProperties`, `@Scheduled`, `@Retryable`,
  `ObjectMapper`, Micrometer, not hand-written HTTP, config parsing, schedulers or retries.

## Common mistakes
| Mistake | Fix |
|---|---|
| New dependency added without asking | Ask first; for a small task write the few lines yourself |
| Own helper for what Kotlin, the JDK or Spring has | Use theirs |
| Loop that fills a `mutableListOf` | `map`, `filter`, `buildList` |
