---
name: svelte-conventions
description: Use when writing, changing or reviewing TypeScript, JavaScript or Svelte code in ciba-dashboard/frontend, including components, routes, load functions, shared state, API calls and their tests.
---

# Svelte and TypeScript Conventions

Svelte 5 with runes, SvelteKit as a static SPA (`adapter-static`, `ssr = false`), strict
TypeScript. These rules apply to code you write or change. Do not rewrite existing code only to
follow them.

Prettier and ESLint enforce formatting and the mechanical rules (`eslint.config.js`,
`.prettierrc`). This skill covers what they do not check. Never disable a lint rule inline to
get a change through; fix the code or ask.

## TypeScript
- No `any`. Data from outside the app (`fetch`, `localStorage`, URL parameters) is `unknown`
  until it is checked or narrowed.
- `type`, not `interface`. No `enum`: use a union of string literals
  (`type Status = 'pending' | 'approved' | 'denied'`).
- Named exports. `export default` only where a tool requires it (`vite.config.ts`,
  `eslint.config.js`).
- No barrel files (`index.ts` that only re-exports).
- No non-null assertion (`value!`) to silence the compiler; handle the `undefined` case.
- Use the platform first (`fetch`, `URL`, `Intl`, `structuredClone`). Add a package only when it
  replaces a lot of code, never for a few lines.

## Svelte components
- Runes only. The compiler runs with `runes: true`, so `export let` and `$:` do not compile, and
  `pnpm check` fails on the deprecation warnings for `<slot>` and `on:click`. Use `$props()`,
  `$derived`, `$state` and snippets (`{#snippet}`, `{@render}`).
- Props have a `Props` type:

  ```svelte
  <script lang="ts">
    type Props = { event: UserEvent; onselect: (id: string) => void };
    let { event, onselect }: Props = $props();
  </script>
  ```
- **A value computed from other values is `$derived`, never `$state` plus `$effect`.**
  `$effect` is only for side effects outside Svelte (timers, `EventSource`, DOM APIs) and
  returns its cleanup:

  ```ts
  // Bad
  let count = $state(0);
  $effect(() => { count = events.length; });

  // Good
  const count = $derived(events.length);

  // $effect only for something outside Svelte, with cleanup
  $effect(() => {
    const source = new EventSource('/api/events/stream');
    source.onmessage = (message) => { events.push(JSON.parse(message.data)); };
    return () => source.close();
  });
  ```
- Components report to their parent through callback props (`onselect`, `onsave`), not
  `createEventDispatcher`. DOM events are attributes: `onclick`, not `on:click`.
- One component per file, file name in PascalCase (`EventTable.svelte`). Split a component
  when its markup no longer fits on one screen.

## SvelteKit
- No server code: no `+page.server.ts`, `+layout.server.ts`, `+server.ts` or form actions. The
  backend is the Spring Boot service under `/api`.
- Load page data in `+page.ts` with `load` and the `fetch` it receives, not in `onMount`.
- All backend calls live in `src/lib/api/`, one module per resource. Components never call
  `fetch` themselves.
- Check `response.ok` and throw an error with status and URL; SvelteKit shows it on
  `+error.svelte`. Never swallow an error in an empty `catch`.
- State shared by several components lives in a `.svelte.ts` module under `src/lib/state/`,
  exported as an object or class with `$state` fields, not in a Svelte store.
- Layout:

  ```
  src/lib/api/         backend calls and their types
  src/lib/components/  reusable components
  src/lib/state/       shared state (*.svelte.ts)
  src/routes/          pages and layouts
  ```

## Before saying "done"
In `ciba-dashboard/frontend` these must be green, and you must show their output:

```bash
pnpm lint    # prettier --check and eslint
pnpm check   # svelte-check (types), fails on warnings
pnpm build
```

`./gradlew build` in `ciba-dashboard` runs the same together with the backend. If you cannot
run a command, say so.

## Common mistakes
| Mistake | Fix |
|---|---|
| `$state` updated in an `$effect` from other state | `$derived` |
| `$effect` without cleanup for a timer or stream | Return the cleanup function |
| `fetch` in a component or `onMount` | `load` in `+page.ts`, call in `src/lib/api/` |
| `await response.json() as Foo` without `response.ok` | Check `ok` first, then narrow |
| `eslint-disable` to pass the lint | Fix the code |
| `+server.ts` for a quick endpoint | Endpoint in the Spring Boot service |
