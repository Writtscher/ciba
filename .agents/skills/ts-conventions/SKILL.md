---
name: ts-conventions
description: Use when writing, changing or reviewing TypeScript or JavaScript code in this repository, in .ts, .js or .svelte files, including types, error handling, modules and dependencies.
---

# TypeScript Conventions

Strict TypeScript (`strict: true`). These rules apply to code you write or change. Do not rewrite
existing code only to follow them.

Prettier and ESLint enforce formatting and the mechanical rules (`eslint.config.js`,
`.prettierrc`). This skill covers what they do not check. Never disable a lint rule inline to
get a change through; fix the code or ask.

## Types
- No `any`. Data from outside the program (`fetch`, `localStorage`, URL parameters,
  `JSON.parse`) is `unknown` until it is checked or narrowed. Do not cast it with `as`.
- `type`, not `interface`. No `enum`: use a union of string literals
  (`type Status = 'pending' | 'approved' | 'denied'`).
- No non-null assertion (`value!`) to silence the compiler; handle the `undefined` case.
- Let TypeScript infer local variables; annotate parameters and exported functions.

## Modules
- Named exports. `export default` only where a tool requires it (`vite.config.ts`,
  `eslint.config.js`).
- No barrel files (`index.ts` that only re-exports).
- Group modules by feature, not by kind (`events.ts`, not `types.ts` plus `utils.ts`).

## Errors
- Throw `Error` objects with context (``new Error(`GET ${url}: ${response.status}`)``), never
  strings.
- `fetch` does not throw on HTTP errors: check `response.ok` before reading the body.
- Never swallow an error in an empty `catch`. Catch only where you can handle the error,
  otherwise let it propagate.
- Await every promise or return it. A floating promise loses its error.

## Dependencies
Use the platform first (`fetch`, `URL`, `Intl`, `structuredClone`, `crypto.randomUUID`). Add a
package only when it replaces a lot of code, never for a few lines.

## Common mistakes
| Mistake | Fix |
|---|---|
| `await response.json() as Foo` | Check `response.ok`, read as `unknown`, narrow |
| `catch {}` or `catch (e) { console.log(e) }` | Handle it or let it propagate |
| `value!` | Check for `undefined` |
| `enum Status` | `type Status = 'a' \| 'b'` |
| `eslint-disable` to pass the lint | Fix the code |
