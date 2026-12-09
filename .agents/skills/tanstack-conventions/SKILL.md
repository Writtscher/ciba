---
name: tanstack-conventions
description: Use when writing, changing or reviewing code with TanStack Router or TanStack Query, including routes, loaders, search params, navigation, queries, mutations and the code that calls a backend API.
---

# TanStack Conventions

General rules for TanStack Router and TanStack Query with React. Where the project fixes
folders, file names or tools, its `AGENTS.md` wins. These rules apply to code you write or
change. Do not rewrite existing code only to follow them.

**REQUIRED:** Load `react-conventions` and `ts-conventions` too.

## Query
- Each backend resource has one API module with three parts: a parse function that narrows
  `unknown`, a fetch function, and a `queryOptions` factory. Components and routes never call
  `fetch`.

  ```ts
  export type EventSummary = { id: string; type: string; createdAt: string };

  export function parseEventSummary(value: unknown): EventSummary {
    if (
      typeof value === 'object' && value !== null &&
      'id' in value && typeof value.id === 'string' &&
      'type' in value && typeof value.type === 'string' &&
      'createdAt' in value && typeof value.createdAt === 'string'
    ) {
      return { id: value.id, type: value.type, createdAt: value.createdAt };
    }
    throw new Error(`Invalid event: ${JSON.stringify(value)}`);
  }

  async function fetchEvents(): Promise<EventSummary[]> {
    const response = await fetch('/api/events');
    if (!response.ok) throw new Error(`GET /api/events: ${response.status}`);
    const body: unknown = await response.json();
    if (!Array.isArray(body)) throw new Error('GET /api/events: expected an array');
    return body.map(parseEventSummary);
  }

  export const eventsQueryOptions = () =>
    queryOptions({ queryKey: ['events'], queryFn: fetchEvents });
  ```
  No generic `fetchJson<T>` with `as T`: it only moves the cast. A schema library the project
  already uses may replace the hand-written parse function.
- The `queryKey` contains every value the `queryFn` uses (`['events', id]`).
- Read single fields from a query result; no `...rest`.
- Changes go through `useMutation`; on success `invalidateQueries` the affected keys.
- There is one `QueryClient` for the app, created once at the app root (in the app provider
  with `useState(() => new QueryClient())`) and passed to the router context. Never create one
  in any other component or with a plain `new QueryClient()` inside a render.

## Router
- The generated route tree is never edited by hand.
- With file-based routing, tests sit next to the route under their normal name
  (`index.browser.test.tsx`). The router plugin does not skip test files by itself, so set
  `"routeFileIgnorePattern": "\\.test\\."` in `tsr.config.json` (read by both the Vite plugin
  and `tsr generate`; an option passed only to the Vite plugin is missed by the CLI) instead of
  naming tests with the `-` prefix. Keep `-` for helper files and folders (`-components/`).
- With file-based routing, the page component lives in its route file, below the `Route`
  export and not exported itself. `autoCodeSplitting` still splits it off. Only parts used by
  several pages move out of the routes folder.
- **Data a page needs on entry is loaded in the `loader` and read with `useSuspenseQuery`**,
  never with `useQuery` plus your own `isPending`/`isError` branches. Loading and errors are
  `pendingComponent` and `errorComponent` on the route:

  ```tsx
  export const Route = createFileRoute('/events')({
    validateSearch: parseEventsSearch,
    loader: ({ context }) => context.queryClient.ensureQueryData(eventsQueryOptions()),
    pendingComponent: () => <p>Loading…</p>,
    errorComponent: ({ error }) => (
      <p role="alert">{error instanceof Error ? error.message : String(error)}</p>
    ),
    component: EventsPage
  });

  // in EventsPage
  const { data: events } = useSuspenseQuery(eventsQueryOptions());
  ```
  Data loaded later on the page (a details panel) uses `useQuery` with its own states.
- **Filter, selection, page and tab are search params**, validated in `validateSearch` from
  `unknown` without `as`, read with `Route.useSearch()` (or `useSearch({ from: '/events' })`
  outside the route module) and set with `navigate({ search: (prev) => ({ ...prev, type }) })`.
  An empty value is `undefined`, so it drops out of the URL; never keep `type=` in it.
- In an event handler, mark the navigation promise as intentionally not awaited:
  `onChange={(e) => void navigate({ search: … })}`. Elsewhere `await` or return it.
- Navigate with `<Link to=…>` or `useNavigate`; never build URL strings or use
  `window.location`.

## Tests
- Test parse functions, `validateSearch` and fetch functions as plain functions with a stubbed
  `fetch`; they need no browser.
- A component that reads search params or uses `Route.*` hooks is rendered inside a router:
  `createRouter` with `createMemoryHistory({ initialEntries: ['/events?type=login'] })`, the
  real route tree and a fresh `QueryClient` (`retry: false`) in the context, wrapped in
  `QueryClientProvider` with the same client.

## Common mistakes
| Mistake | Fix |
|---|---|
| `response.json() as T`, `fetchJson<T>` | Parse function in the API module |
| Loader plus `useQuery` with `isPending` | `useSuspenseQuery`, `pendingComponent`, `errorComponent` |
| Filter or selection in `useState` | Search param |
| `fetch` in a component or route | Function in the API module |
| `queryKey` without the `id` | Put every input in the key |
| `new QueryClient()` in a component | The app's single client from the app provider |
