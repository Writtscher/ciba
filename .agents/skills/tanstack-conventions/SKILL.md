---
name: tanstack-conventions
description: Use when writing, changing or reviewing routes, loaders, search params, navigation, queries or mutations in ciba-dashboard/frontend (TanStack Router, TanStack Query), or code that calls the backend API.
---

# TanStack Conventions

TanStack Router (file-based) and TanStack Query in `ciba-dashboard/frontend`. These rules
apply to code you write or change. Do not rewrite existing code only to follow them.

**REQUIRED:** Load `react-conventions` and `ts-conventions` too.

## Layout
```
src/api/<resource>.ts    fetch, parse and queryOptions of one backend resource
src/components/          components used by several pages
src/<feature>/           page component and its parts, e.g. src/events/events-page.tsx
src/routes/              route files only
```

## Query
- Every backend call lives in `src/api/<resource>.ts`, with three parts: a parse function that
  narrows `unknown`, a fetch function, and a `queryOptions` factory. Components and routes never
  call `fetch`.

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
  No generic `fetchJson<T>` with `as T`: it only moves the cast.
- The `queryKey` contains every value the `queryFn` uses (`['events', id]`). oxlint checks it.
- Read single fields from a query result; no `...rest`.
- Changes go through `useMutation`; on success `invalidateQueries` the affected keys.
- There is one `QueryClient`, created in `main.tsx` and passed in the router context.

## Router
- `src/routeTree.gen.ts` is generated; never edit or commit it. Files in `src/routes/` that are
  not routes start with `-`.
- A route file only wires; the component lives outside `src/routes/` so the router can split
  the code.
- **Data a page needs on entry is loaded in the `loader` and read with `useSuspenseQuery`**,
  never with `useQuery` plus your own `isPending`/`isError` branches. Loading and errors are
  `pendingComponent` and `errorComponent` on the route:

  ```tsx
  export const Route = createFileRoute('/events')({
    validateSearch: parseEventsSearch,
    loader: ({ context }) => context.queryClient.ensureQueryData(eventsQueryOptions()),
    pendingComponent: () => <p>Lade…</p>,
    errorComponent: ({ error }) => (
      <p role="alert">{error instanceof Error ? error.message : String(error)}</p>
    ),
    component: EventsPage
  });

  // src/events/events-page.tsx
  const { data: events } = useSuspenseQuery(eventsQueryOptions());
  ```
  Data loaded later on the page (a details panel) uses `useQuery` with its own states.
- **Filter, selection, page and tab are search params**, validated in `validateSearch` from
  `unknown` without `as`, read with `Route.useSearch()` (or `useSearch({ from: '/events' })`
  outside the route file) and set with `navigate({ search: (prev) => ({ ...prev, type }) })`.
  An empty value is `undefined`, so it drops out of the URL; never keep `type=` in it.
- In an event handler, mark the navigation promise as intentionally not awaited:
  `onChange={(e) => void navigate({ search: … })}`. Elsewhere `await` or return it.
- Navigate with `<Link to=…>` or `useNavigate`; never build URL strings or use
  `window.location`.

## Tests
- Test parse functions, `validateSearch` and fetch functions as plain functions (`*.test.ts`,
  in Node) with a stubbed `fetch`.
- A component that reads search params or uses `Route.*` hooks is rendered inside a router:
  `createRouter` with `createMemoryHistory({ initialEntries: ['/events?type=login'] })`, the
  real route tree and a fresh `QueryClient` (`retry: false`) in the context, wrapped in
  `QueryClientProvider` with the same client. Vite's router plugin generates
  `routeTree.gen.ts` during the test run.

## Common mistakes
| Mistake | Fix |
|---|---|
| `response.json() as T`, `fetchJson<T>` | Parse function in `src/api/` |
| Loader plus `useQuery` with `isPending` | `useSuspenseQuery`, `pendingComponent`, `errorComponent` |
| Filter or selection in `useState` | Search param |
| `fetch` in a component or route | Function in `src/api/` |
| `queryKey` without the `id` | Put every input in the key |
| `new QueryClient()` in a component | The one from `main.tsx` |
