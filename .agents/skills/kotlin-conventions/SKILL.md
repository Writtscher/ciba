---
name: kotlin-conventions
description: Use when writing, changing or reviewing Kotlin code, production code or tests. Conventions for class layout, constants, logging, files, breaking call chains, visibility, constructor parameters, deferred work, lambda blocks in call chains, error handling, mutable state, KDoc and dependencies.
---

# Kotlin Conventions

Conventions for Kotlin code in this repository, production code and tests alike, taken over from
the team skill `dias-kotlin-conventions` and extended by "Dependencies". Where both say
something, this skill wins. Test-specific rules are in `dias-mockk-kotest-testing`. These rules
apply to code you write or change. Do not rewrite existing code only to follow them.

## Class layout
Order the members of a class like this:
1. Constructor properties, sorted alphabetically (see "Constructor properties").
2. Public functions.
3. The `companion object`.
4. Private functions.
5. Private helper classes (see "Files").

## Constants and loggers
- Declare the constants of a class in a `companion object` inside that class,
  not as top-level `const val`.
- Make the `companion object` `private` when only the class itself uses its
  members. Its members then need no `private` of their own.
- Keep the `companion object` non-private when other classes or tests use a
  constant from it.
- The logger of a class also goes into the `companion object`, as a private
  member.

## Logging
- Log with kotlin-logging (`io.github.oshai:kotlin-logging-jvm`):
  `val log = KotlinLogging.logger {}` and lambda messages such as
  `log.warn(e) { "…" }`. If the repo does not have the library yet, propose
  adding it instead of using SLF4J directly.
- When you pass the cause (`log.warn(e) { … }`, `log.error(e) { … }`), do not
  repeat `${e.message}` in the message: the stack trace already shows it.
- Put variable values in a log message in square brackets:
  `"Keycloak not reachable, status: [$status]"`.
- The same applies to exception messages:
  `IllegalStateException("Unknown tenant: [$tenant]")`.

## Files
- Every top-level class gets its own file named after it, including small data
  classes and result types.
- A helper class that only one class uses (e.g. the response type of a remote
  call) is a `private` nested class inside that class, at the end of the class.
- Make a nested class non-private only when it has to be:
  - it appears in a non-private signature of the outer class; the compiler
    rejects `private` there (e.g. nested `@ConfigurationProperties` groups);
  - another class uses it;
  - a framework documents that it cannot use private classes (e.g. JUnit
    `@Nested`).
  Reflection alone is no reason: Jackson binds private nested classes.

## Break chained calls
- A chain with 3 or more calls (dots after the receiver; a property access
  counts as a call, and so does a safe call `?.`) must not stay on one line.
  Put each call on its own line:

  ```kotlin
  // bad
  factory.create(session).circuitBreakerRegistry.defaultConfig
  config.get(URL_PROPERTY)?.trim()?.takeIf { it.isNotEmpty() }

  // good
  factory
      .create(session)
      .circuitBreakerRegistry
      .defaultConfig
  config
      .get(URL_PROPERTY)
      ?.trim()
      ?.takeIf { it.isNotEmpty() }
  ```

- Applies to production code and tests. Our ktlint setup does not enforce it;
  check it in reviews.

## Visibility
- Use `internal` only where it protects a module boundary, i.e. when other
  modules compile against this one. In a single-module repo it restricts nobody;
  leave it out.

## Constructor properties
- Sort the properties of a class constructor alphabetically.
- Exceptions: exception classes keep `message, cause`, matching the superclass
  constructor. Function parameters are not sorted. Fields of a test class that
  depend on each other keep the order they need.
- Name the arguments of a call only where a swap would still compile, because
  re-sorting the properties must not swap values silently:
  - two or more parameters of the same or an assignable type
    (`ReportContext(channel = …, customerId = …, tenantName = …)`, all `String`);
  - a literal whose meaning is not visible (`null`, `true`, a number, a string);
  - a skipped parameter with a default.
- Otherwise pass the arguments positionally: the types differ, so the compiler
  catches a swap, and the expressions already say what they are
  (`OtpSessionStore(context.authenticationSession, customer.customerId)`).
- Within one call, name all arguments or none.

## Constructor parameters
- Add a constructor parameter when production code passes different values.
- Do not add one only so that a test can use a smaller value (e.g. a batch
  size). Derive the test's expectations from the production constant instead,
  so the test keeps testing the boundary when the constant changes.
- A parameter that makes a test possible at all (a collaborator, a clock) is fine.

## Deferred work
- Do not pass `Lazy<T>` as a constructor parameter to defer building a value.
  If the value depends on a call (a request, a realm, a session), build it in
  the function that needs it, from that call's arguments. If the function needs
  a seam for tests, take a function parameter `(Input) -> T` instead.
- Do not capture call-specific state when constructing an object only so
  that a later `lazy { … }` can use it; read it where it is used.

  ```kotlin
  // bad
  val realm = session.context.realm
  OtpAuthenticator(realmSetup = lazy { RealmSetup.from(clock, realm) })

  // good
  OtpAuthenticator(realmSetup = { realm -> RealmSetup.from(clock, realm) })
  // in the step: realmSetup(context.realm)
  ```

- `by lazy` for a property that the object itself owns and computes once
  (e.g. a compiled regex) stays fine.

## Lambda blocks in a call chain
- When a call with a trailing lambda is followed by another call
  (`runCatching { … }.onFailure { … }`, `.getOrElse`, `.fold`, `.getOrNull`),
  write the block on its own lines and attach the next call directly to the
  closing brace. Do not keep the block on one line and start the next call on a
  new line:

  ```kotlin
  // bad
  runCatching { processRequest(context, customerResult, entry) }
      .onFailure { e ->
          showErrorPage(context, EventCategory.ERROR)
      }

  // good
  runCatching {
      processRequest(context, customerResult, entry)
  }.onFailure { e ->
      showErrorPage(context, EventCategory.ERROR)
  }
  ```

- ktlint accepts both forms, so it does not enforce this rule; check it in
  reviews. Applies to tests as well.

## Error handling
- Catch an exception only where it can really occur: input from outside
  (form fields, configuration, response bodies), I/O and network calls, and the
  one error boundary at the framework entry point (e.g. the SPI method Keycloak
  calls).
- Before adding `try`/`catch` or `runCatching`, check what the call actually
  does. Do not guard calls that only change memory or cannot fail with the
  given input (removing a map entry, building a meter with fixed names, a
  logger call). Guarding them adds code, tests and documentation for a case
  that does not exist.
- When consecutive steps get the same handling on failure, wrap them in one
  block instead of chaining or nesting two.

## Mutable state
- Prefer expressions (`map`, `flatMap`, `fold`, `partition`, `generateSequence`, …)
  over `var` and mutable collections when they read at least as clearly.
- A local `var` or mutable collection is fine when it is clearer. Return results
  from functions instead of passing a mutable collection in to collect them.

## KDoc
- Write KDoc on the central public entry points of a feature: what it does, its
  side effects and what happens on failure, in one to three sentences.
- Explain non-obvious decisions where they are made: transaction boundaries,
  stop conditions, intentionally kept behaviour. Say why, not what.
- No KDoc on data classes, getters or self-explanatory private helpers, and no
  `@param`/`@return` that only repeat the name. KDoc is read in the IDE and in
  reviews; it is not published as API documentation.
- No references to specs, plans or design documents in KDoc or comments
  (e.g. "Spec 7.5", "see plan, Task 9"). They go stale and the reader cannot
  follow them. State the reason itself; facts the team maintains belong in the
  README.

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
