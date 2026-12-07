---
name: svelte-conventions
description: Use when writing, changing or reviewing Svelte components or SvelteKit routes in ciba-dashboard/frontend, including load functions, shared state, API calls and their tests.
---

# Svelte Conventions

Svelte 5 with runes, SvelteKit as a static SPA (`adapter-static`, `ssr = false`). These rules
apply to code you write or change. Do not rewrite existing code only to follow them.

**REQUIRED:** Load the `ts-conventions` skill too; it covers types, errors and dependencies.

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
    source.onmessage = (message) => { events.push(parseEvent(message.data)); };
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
- An HTTP error becomes a thrown `Error` in `src/lib/api/`; SvelteKit shows it on
  `+error.svelte`.
- State shared by several components lives in a `.svelte.ts` module under `src/lib/state/`,
  exported as an object or class with `$state` fields, not in a Svelte store.
- Layout:

  ```
  src/lib/api/         backend calls and their types
  src/lib/components/  reusable components
  src/lib/state/       shared state (*.svelte.ts)
  src/routes/          pages and layouts
  ```

## Tests
The general rules are in `ts-conventions`. For Svelte:

- Test a component in the browser with `render` from `vitest-browser-svelte`, not in jsdom. The
  test file is `EventTable.svelte.test.ts` next to `EventTable.svelte`; for a route it is
  `page.svelte.test.ts` next to `+page.svelte` (files starting with `+` are reserved).
- Find elements the way a user does: by role and text
  (`screen.getByRole('button', { name: 'Speichern' })`). No CSS selectors, no access to the
  component's internal state.
- Assert with `await expect.element(locator)`; it retries until the DOM has updated. No
  `tick()` or waiting.
- Test shared state in `.svelte.ts` modules directly, without a component. The test file must end
  in `.svelte.test.ts` so runes compile. Wrap code that creates an `$effect` in `$effect.root`
  and call its cleanup at the end of the test.
  **Unverified:** no `.svelte.ts` module had a test yet when this rule was written. When you write
  the first such test, check that the file name and `$effect.root` work as described, then
  correct this rule if needed and delete this note.
- Test a `load` function as a plain function with a stubbed `fetch`.

## Before saying "done"
In `ciba-dashboard/frontend` these must be green, and you must show their output:

```bash
pnpm lint    # prettier --check and eslint
pnpm check   # svelte-check (types), fails on warnings
pnpm test    # vitest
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
| `+server.ts` for a quick endpoint | Endpoint in the Spring Boot service |
