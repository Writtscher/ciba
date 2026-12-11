---
name: go-conventions
description: Use when writing, changing or reviewing Go code, production code or tests, including HTTP handlers, repositories, message consumers and their unit tests.
---

# Go Conventions

Idiomatic Go as in Effective Go and the Go Code Review Comments. These rules apply to code
you write or change. Do not rewrite existing code only to follow them.

## Naming
- Short, clear names. Short-lived locals stay short (`r`, `w`, `ctx`, `err`); package-level
  names say what they are.
- No stutter: `events.Handler`, not `events.EventsHandler`.
- Initialisms keep one case: `ID`, `URL`, `HTTP`, `userID`.
- Package names are lowercase and singular, never `util`, `common` or `helpers`.
- Getters have no `Get` prefix: `Port()`, not `GetPort()`.

## Formatting
- `gofmt` decides the layout; it does not wrap long lines, so wrap them yourself.
- A call puts each argument on its own line, with a trailing comma, when it has more than one
  argument and one of them is a call with arguments or a composite literal with elements
  (struct, map, slice; an empty `T{}` does not count), or when the call does not fit in 100
  characters:

  ```go
  srv := server.New(
  	cfg.Port,
  	registry,
  	health.NewHandler(health.NewService(consumer, db)),
  	events.NewHandler(eventService),
  )
  ```

  Short calls such as `errors.Is(err, ErrNotFound)`, `t.Run(tt.name, func(t *testing.T) {`
  or `handle(t.Context(), service, msg)` stay on one line.
- A function signature that does not fit in 100 characters puts each parameter on its own line
  the same way; parameters of one type may share a line (`url, stream, consumer string,`).
- Calls whose arguments are a format string with its values or key-value pairs stay on one line
  while it fits: `fmt.Errorf`, `t.Errorf`, `t.Fatalf`, `slog.Info(msg, "id", id, …)`.

## Packages and interfaces
- Group packages by feature (`events`, `health`), not by layer (`handlers`, `services`, `models`).
- Define an interface where it is used, with only the methods the user needs. Constructors
  take and return concrete types.
- Use `internal/` for everything that is not a public API.
- No global mutable state, no `init()` for wiring. Wire in `main`.

## Errors
- Return errors, do not panic. `panic` only for programmer errors and for `Must…` functions at
  startup, never for input from a request, a message or the database.
- Wrap with context: `fmt.Errorf("select user event %s: %w", id, err)`. The message is
  lowercase, without a final period and without "failed to".
- Expected cases are sentinel errors (`var ErrEventNotFound = errors.New(...)`), checked with
  `errors.Is`. Use `errors.As` for typed errors. Never compare `err.Error()` strings.
- Handle an error once: either log it or return it, never both.
- The happy path stays unindented: handle the error and `return` early, no `else` after it.

## Context and concurrency
- `ctx context.Context` is the first parameter of every function that does I/O. Never store
  it in a struct.
- Every goroutine has a defined end: it stops when `ctx` is done or its channel is closed.
- Protect shared state with `sync.Mutex` or `sync/atomic`, and write a comment saying who
  reads and writes it.
- Close what you open (`defer rows.Close()`, `defer conn.Close()`) right after the error check.

## Logging
- Only `log/slog`, with key-value pairs: `slog.ErrorContext(ctx, "user event not read", "id", id, "error", err)`.
- The message is lowercase and describes what happened. Values go into attributes, not into
  the message.

## Documentation
- Every exported identifier has a doc comment that starts with its name, constructors too:
  `// NewHandler returns a Handler that reads events through service.`
- Every package has one package comment (`// Package events ...`).
- Comments explain why, not what the code already says.

## Tests
- Use the standard `testing` package. No assertion libraries, no mock generators: hand-written
  stubs that implement the small interface.
- Structure each test as `// given`, `// when`, `// then`.
- Use table-driven tests with `t.Run` when cases differ only in input and expected result.
- **Check one thing per `if`**, and report got and want. A combined check hides which part failed:

  ```go
  // Bad
  if err != nil || response.Code != http.StatusOK {
  	t.Fatalf("code = %d, err = %v", response.Code, err)
  }

  // Good
  if err != nil {
  	t.Fatalf("FindUserEvent() error = %v", err)
  }
  if response.Code != http.StatusOK {
  	t.Errorf("code = %d, want %d", response.Code, http.StatusOK)
  }
  ```
- `t.Fatalf` when the test cannot continue, otherwise `t.Errorf`. Use `t.Helper()` in helpers.
- `t.Context()` instead of `context.Background()`.
- Call `t.Parallel()` in every test and every `t.Run` subtest where possible. Leave it out only
  when the test calls `t.Setenv`, changes global state or shares a resource with other tests
  (e.g. one database). A library can hold global state too: if `go test -race` reports a race
  inside a dependency, run those tests sequentially and say why in a comment.
- Inject time and randomness (`now func() time.Time`) instead of sleeping.

## Dependencies
- Never add a module to `go.mod` without asking first, a `golang.org/x` module neither.
- A small, simple task that needs no extra module: write it yourself.
- But never rebuild what the standard library or a `golang.org/x` module already offers; use
  it. If that `golang.org/x` module is not in `go.mod` yet, ask before adding it.

Before writing a helper, check the standard library, the `golang.org/x` modules and the modules
already in `go.mod`. Examples:
- Run goroutines that stop together on the first error: `errgroup.WithContext` from
  `golang.org/x/sync/errgroup`, not your own channels, `WaitGroup` and `cancel`.
- Slices and maps: `slices.Contains`, `slices.Sort`, `slices.Equal`, `maps.Keys`, not loops.
- Wait for goroutines: `sync.WaitGroup` (`wg.Go`), stop on a signal:
  `signal.NotifyContext`, run once: `sync.Once`/`sync.OnceValue`, errors: `errors.Join`.
- `min`, `max`, `clear`, `strings.Cut`, `cmp.Compare`, `context.AfterFunc`.

## Before saying "done"
In the directory of the Go module (the one with `go.mod`) these must be green, and you must
show their output:

```bash
go generate ./...   # only if the module has //go:generate directives and their inputs changed
gofmt -l .          # prints nothing
go vet ./...
go test -race ./...
```

If the repository wraps these in a Makefile or lists other commands in its `AGENTS.md`, run
those too. If you cannot run a command, say so. Do not claim the code compiles. A test that
is skipped (e.g. no Docker for Testcontainers) counts as not run.

## Common mistakes
| Mistake | Fix |
|---|---|
| `if err != nil || x != want` in a test | One `if` per check, with got and want |
| Error logged and returned | Return it wrapped; log once at the edge (handler, `main`) |
| Interface next to the implementation | Move it to the user, keep only the needed methods |
| `NewX` without a doc comment | Add `// NewX returns ...` |
| `context.Background()` in a handler or test | `r.Context()` or `t.Context()` |
| New module added without asking | Ask first; for a small task write the few lines yourself |
| Own `runAll` with channels and `cancel` | `errgroup.WithContext` |
| Own helper for what the standard library or `golang.org/x` has | Use theirs; ask before adding a `golang.org/x` module that is not in `go.mod` |
