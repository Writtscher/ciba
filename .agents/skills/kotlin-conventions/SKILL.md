---
name: kotlin-conventions
description: Use when writing, changing or reviewing Kotlin code, production code or tests, including unit tests with JUnit 5, mockk and Kotest matchers. Conventions for hexagonal architecture and packages (config package), class layout, logging, files, call chains, constructors, error handling, KDoc, dependencies, mocking, assertions and test structure.
---

# Kotlin Conventions

General conventions for Kotlin code. Where the project's `AGENTS.md` says otherwise, it wins.
These rules apply to code you write or change. Do not rewrite existing code only to follow them.

The rules are grouped by where they apply: "General" to production code and tests,
"Production code" only to `src/main`, "Tests" only to `src/test`.

## General (production code and tests)

### Class layout
Order the members of a class like this:
1. Constructor properties, sorted alphabetically (see "Constructor properties").
2. Public functions.
3. The `companion object`.
4. Private functions.
5. Private helper classes (see "Files").

### Constants and loggers
- Declare the constants of a class in a `companion object` inside that class,
  not as top-level `const val`.
- Make the `companion object` `private` when only the class itself uses its
  members. Its members then need no `private` of their own.
- Keep the `companion object` non-private when other classes or tests use a
  constant from it.
- The logger of a class also goes into the `companion object`, as a private
  member.

### Logging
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

### Files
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

### Visibility
- Use `internal` only where it protects a module boundary, i.e. when other
  modules compile against this one. In a single-module repo it restricts nobody;
  leave it out.

### Constructor properties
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

### Break chained calls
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

### Lambda blocks in a call chain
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

### Mutable state
- Prefer expressions (`map`, `flatMap`, `fold`, `partition`, `generateSequence`, …)
  over `var` and mutable collections when they read at least as clearly.
- A local `var` or mutable collection is fine when it is clearer. Return results
  from functions instead of passing a mutable collection in to collect them.

### Dependencies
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

### Multiline calls
- Calls with more than 2 arguments that do not fit on one line put each argument on its own
  line with a trailing comma (ktlint enforces it).

## Production code

### Architecture (hexagonal)
Services follow the hexagonal architecture (ports and adapters). Below the base package
(e.g. `de.ciba.dashboard`), split the code by role:

```
domain/            business model and rules; plain Kotlin, no Spring, gRPC, HTTP or JPA types
application/       use cases that orchestrate the domain
  port/inbound/    interfaces the inbound adapters call (use cases)
  port/outbound/   interfaces the use cases need from the outside (repositories, remote services)
adapter/
  inbound/<tech>/  drives the application: REST controllers (`inbound/web`), message listeners, …
  outbound/<tech>/ implements an outbound port: gRPC and HTTP clients (`outbound/grpc`), databases, …
config/            all Spring configuration: `@Configuration` classes, `@ConfigurationProperties`,
                   client and bean setup (e.g. gRPC stubs)
```

- Dependencies point inwards: `adapter` → `application` → `domain`. `domain` and
  `application` never import from `adapter` or `config`, nor framework types of an adapter
  (generated gRPC or Protobuf classes, `ResponseEntity`, entities).
- Adapters map between their own types (request and response DTOs, Protobuf messages) and the
  domain types at the boundary; a DTO never reaches a use case.
- An adapter talks to the application only through a port; it never calls another adapter.
- `config` is the only place that wires the pieces together. A `@Configuration` class never
  sits next to a controller or a client, even if it only serves that one.
- Configuration values are bound in `config` with `@ConfigurationProperties`, whoever needs
  them:
  - Technical values (targets, URLs, timeouts, pool sizes) are read by `config` and the
    adapters, which may inject the properties class.
  - Business values (defaults, limits, durations of the domain) reach the use cases as a
    plain object from `domain`, e.g. `PermissionPolicy`: a `@Bean` in `config` builds it from
    the properties class. `application` and `domain` never inject a properties class.

  ```kotlin
  // domain/PermissionPolicy.kt
  data class PermissionPolicy(
      val defaultPermissions: List<String>,
      val maxPermissions: Int,
  )

  // config/PermissionProperties.kt
  @ConfigurationProperties("ciba.permissions")
  data class PermissionProperties(
      val defaultPermissions: List<String>,
      val maxPermissions: Int,
  )

  // config/PermissionConfig.kt
  @Bean
  fun permissionPolicy(properties: PermissionProperties) =
      PermissionPolicy(properties.defaultPermissions, properties.maxPermissions)
  ```
- A use case that only passes a call through to one outbound port still gets its inbound
  port; keep the layers even when they are thin.
- Name the packages `inbound` and `outbound`, not `in` and `out`: `in` is a Kotlin keyword
  and would need backticks in every `package` and `import`.
- The bootstrap class (`@SpringBootApplication`) stays in the base package.

### Constructor parameters
- Add a constructor parameter when production code passes different values.
- Do not add one only so that a test can use a smaller value (e.g. a batch
  size). Derive the test's expectations from the production constant instead,
  so the test keeps testing the boundary when the constant changes.
- A parameter that makes a test possible at all (a collaborator, a clock) is fine.

### Deferred work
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

### Error handling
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

### KDoc
- Write KDoc on the central public entry points of a feature: what it does, its
  side effects and what happens on failure, in one to three sentences.
- Explain non-obvious decisions where they are made: transaction boundaries,
  stop conditions, intentionally kept behaviour. Say why, not what.
- No KDoc on data classes, getters or self-explanatory private helpers, and no
  `@param`/`@return` that only repeat the name. KDoc is read in the IDE and in
  reviews; it is not published as API documentation.
- No references to specs, plans or design documents in KDoc or comments
  (e.g. "Spec 7.5", "see plan, Task 9"). They go stale and the reader cannot
  follow them. State the reason itself; facts that are maintained belong in the
  README.

## Tests

Tests use **JUnit 5 as the runner** (`@Test`, `@ParameterizedTest`,
`@BeforeEach`), **mockk** for mocking, and **Kotest matchers** for assertions
(`io.kotest.matchers.*`, `io.kotest.assertions.throwables.*`). This is NOT
Kotest-spec style — do not write `StringSpec`/`FunSpec`/`BehaviorSpec`; the Kotest
runner is not on the classpath, only its matchers. Test classes are `*Test` with
`class XxxTest`.

### Mocking (mockk)
- **Never use `relaxed = true`** on any mock. Stub every method that gets called.
- Declare shared mocks as `private val` fields; stub them immediately after construction
  or in `@BeforeEach`. Example: `private val mock = mockk<Foo>()` then
  `every { mock.method() } returns value` in `@BeforeEach`.
- Stubs that vary per test go inside the test function (override the shared stub).
- `just Runs` for `Unit`-returning methods: `every { mock.method() } just Runs`.
- Pass-through / lambda-executing stubs: `answers { firstArg() }`,
  `answers { secondArg<...>()(a, b) }`.
- Kotlin `object`s must be `mockkObject(...)` in `@BeforeEach` and
  `unmockkObject(...)` in `@AfterEach` (they leak across classes otherwise).
- For suspend functions use `coEvery`/`coVerify`/`coAnswers` (drop-in coroutine variants).

### Assertions (Kotest matchers)
- Use matchers: `shouldBe`, `shouldNotBe`, `shouldContainExactly`, `shouldBeEmpty`,
  `shouldHaveSize`, `shouldBeTrue`, `shouldNotBeNull`, `shouldBeInstanceOf<T>()`, …
- Exceptions: `shouldThrow<T> { ... }` (capture + assert `.message`), or
  `shouldNotThrowAny { ... }` — not JUnit `assertThrows`.
- Assert the FULL result, not only a status code
  (e.g. `response.status shouldBe 200` AND `response.entity shouldBe expected`).

### Verify blocks
- Consolidate multiple `verify { }` calls into ONE block when they belong to the
  same logical assertion. Group all "not called" checks into one
  `verify(exactly = 0) { ... }` block.
- Capture with `slot<T>()` + `capture(slot)` instead of `any()` when the captured
  value must be asserted, then assert `slot.captured`.

### Paging, batches and many mocks
- Derive test data and expectations from the production constant that drives the
  behaviour (`SCAN_BATCH_SIZE + 1`, not `501`), see "Constructor parameters". A hard-coded value silently stops
  testing the boundary when the constant changes.
- When a test creates hundreds of mocks, match them by reference with `refEq(mock)`
  in `every` and `verify`. The default `eq` matcher calls `equals` on the mocks, which
  mockk records as invocations; with hundreds of mocks this grows quadratically and
  ends in an `OutOfMemoryError`.
- `@Timeout` does not stop a test stuck in an endless loop: in its default mode JUnit
  only interrupts the thread, and a loop that never checks the interrupt keeps the
  build hanging. When the code under test loops over a stubbed source (paging,
  polling), count the calls in the stub and `fail(...)` once they exceed what a
  correct run needs, so a wrong loop condition fails fast with a clear message.

### Structure
- Every test has commented `// given`, `// when`, `// then` sections (merge to
  `// when / then` when act+assert collapse).
- Use `@ParameterizedTest` + `@CsvSource` for data-driven tests, not near-duplicate
  methods.
- Test class sits in the SAME package as the production class (mirror src/main 1:1),
  so it can reach package-level declarations such as the production constants.
- Helper builders/stubbers are `private fun buildXxx()` / `stubXxx()` in the class,
  only when used by more than one test (see "Inline single-use initialisations");
  shared helpers go in a `shared` test package. No abstract test base classes.

### One method under test per test
- Each test exercises exactly ONE production method in its `// when` block.
  Never combine several methods under test in one test, even trivial ones
  (`getId`, `getName`, `isInternal`, …).
- Methods needed only to reach the state under test (e.g. `init` before
  `create`) belong in `// given`, not in `// when`.
- Name the test after the method under test:
  `` `getId returns default` ``, `` `create returns provider after init` ``.
- No exceptions: this also applies to `Unit` methods without observable
  effect (e.g. empty lifecycle methods). `postInit` and `close` each get their
  own `shouldNotThrowAny { }` test.
- Methods only needed to observe the result (e.g. `create` after `init` under
  test) belong in `// then`, not in `// when`.
- A method of another class (e.g. `provider.close()` in a factory test) goes
  into that class's own test class.

### Extract a repeated access prefix
- "Break chained calls" (general rules) applies to tests too; in assertions prefer extracting
  a shared prefix instead.
- If statements would otherwise contain a chain of 3 or more calls starting
  with the same prefix (e.g. `requestSlot.captured`), extract that prefix.
  Extract only as far as needed to get below 3 calls — `request.header.client`
  stays as is.
- Up to 3 consecutive uses: assign the prefix to a well-named local `val`
  (`request`, `response`, `reason` — what it is, not where it came from):

  ```kotlin
  val request = requestSlot.captured
  request.login shouldBe "user"
  request.header.client shouldBe 1L
  request.header.source shouldBe 3L
  ```

- More than 3 consecutive uses: use `with(...)` (next rule).

### Use `with(...)` for more than 3 consecutive uses
- In tests, if the same variable or expression is the receiver of more than 3
  consecutive statements, wrap them in `with(receiver) { … }` instead of
  repeating the receiver:

  ```kotlin
  // bad
  cbConfig.slidingWindowSize shouldBe 40
  cbConfig.minimumNumberOfCalls shouldBe 5
  cbConfig.permittedNumberOfCallsInHalfOpenState shouldBe 7
  cbConfig.failureRateThreshold shouldBe 25.5f

  // good
  with(cbConfig) {
      slidingWindowSize shouldBe 40
      minimumNumberOfCalls shouldBe 5
      permittedNumberOfCallsInHalfOpenState shouldBe 7
      failureRateThreshold shouldBe 25.5f
  }
  ```

- Pass the expression directly (`with(requestSlot.captured)`); do not first
  assign a `val` that is only used as the `with` receiver. Exception: the
  result of the `// when` block is always assigned to a `val` there and then
  passed to `with(...)` in `// then` (see next rule).
- Only consecutive statements count; the block contains only statements on
  that receiver. Up to 3 uses stay as they are.

### Inline single-use initialisations — no helper method
- An expression that is used in only ONE place of the test class is written
  inline where it is needed, assigned to a well-named local `val` if required.
  Do not extract it into a `private fun` of the test class.
- Helper methods (`buildXxx()` / `stubXxx()`) are only for code reused by
  several tests.
- The result of the call under test is assigned in `// when` and asserted in
  `// then`:

  ```kotlin
  // bad
  // when / then
  with(customerServiceConfig()) { … }

  private fun customerServiceConfig(): CircuitBreakerConfig =
      factory
          .create(session)
          .customerServiceCircuitBreaker
          .circuitBreakerConfig

  // good
  // when
  val circuitBreakerConfig = factory
      .create(session)
      .customerServiceCircuitBreaker
      .circuitBreakerConfig

  // then
  with(circuitBreakerConfig) { … }
  ```

### Wrap long `every { … } returns …` stubs inside the lambda
- If a stub does not fit into one line (`max_line_length`), put the stubbed
  call on its own line inside the lambda and keep `} returns …` together.
  Never break after `returns`:

  ```kotlin
  // bad (what ktlint produces on its own)
  every { config.getInt("minimumNumberOfCalls", DEFAULT_MINIMUM_NUMBER_OF_CALLS) } returns
      DEFAULT_MINIMUM_NUMBER_OF_CALLS

  // good
  every {
      config.getInt("minimumNumberOfCalls", DEFAULT_MINIMUM_NUMBER_OF_CALLS)
  } returns DEFAULT_MINIMUM_NUMBER_OF_CALLS
  ```

- Same for `coEvery`, `answers`, `throws` and `just Runs`.
- ktlint cannot enforce this, but it keeps the manual form unchanged.

## Common mistakes
| Mistake | Fix |
|---|---|
| New dependency added without asking | Ask first; for a small task write the few lines yourself |
| `@Configuration` next to the controller or client | Move it into `config/` |
| Use case injects a `@ConfigurationProperties` class | Build a plain domain object from it in `config/` and inject that |
| Controller or client calls the domain without a port | Go through `application/port/inbound` or `port/outbound` |
| Own helper for what Kotlin, the JDK or Spring has | Use theirs |
| Loop that fills a `mutableListOf` | `map`, `filter`, `buildList` |
| `relaxed = true` on a mock | Stub every method that is called |
| JUnit `assertThrows` | `shouldThrow<T> { }` and assert `.message` |
| Two methods under test in one `// when` | One test per method |
