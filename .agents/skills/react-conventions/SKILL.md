---
name: react-conventions
description: Use when writing, changing or reviewing React components or hooks in ciba-dashboard/frontend, including state, effects, event streams (EventSource) and their browser tests.
---

# React Conventions

React 19 with TypeScript, a client-only SPA built by Vite. These rules apply to code you write
or change. Do not rewrite existing code only to follow them.

**REQUIRED:** Load `ts-conventions` (types, errors, tests) and, for routes or server data,
`tanstack-conventions`.

## Components
- Function components only. Props have a `Props` type; no `React.FC`:

  ```tsx
  type Props = { events: EventSummary[]; onSelect: (id: string) => void };

  export function EventTable({ events, onSelect }: Props) {
  ```
- One exported component per file, file name in kebab-case (`event-table.tsx`). Split a
  component when it no longer fits on one screen.
- Children report to their parent through `on…` callback props.
- `key` is a stable ID from the data, never the array index.
- No `forwardRef`: in React 19 `ref` is a normal prop.

## State and effects
- **A value computed from props or state is computed during render**, never `useState` plus
  `useEffect`:

  ```tsx
  // Bad
  const [visible, setVisible] = useState(events);
  useEffect(() => setVisible(events.filter(byType)), [events]);

  // Good
  const visible = events.filter(byType);
  ```
- State that belongs in the URL (filter, selected item, page, open tab) is a search param, not
  `useState` (see `tanstack-conventions`). `useState` is for what may get lost on reload:
  an open dropdown, the text of an unsaved input.
- **Server data comes from TanStack Query, never from `fetch` in `useEffect`** — also for data
  loaded later on the page:

  | Case | Use |
  |---|---|
  | Part of the page loads after the first render | `useQuery` in that component |
  | Load on click, expand or when a filter is set | `useQuery({ ...options, enabled: open })` |
  | "Load more", infinite scroll | `useInfiniteQuery` |
  | Reload regularly | `refetchInterval` |
- `useEffect` only synchronises with something outside React (`EventSource`, timers, DOM APIs)
  and always returns its cleanup. A stream writes into the query cache; parse each message
  with the parse function from `src/api/`, never `JSON.parse(...) as T`. An invalid message is
  logged with context and skipped, so the stream keeps running. Listen with `addEventListener`
  (oxlint rejects `onmessage =`):

  ```tsx
  useEffect(() => {
    const source = new EventSource('/api/events/stream');
    source.addEventListener('message', (message: MessageEvent<string>) => {
      let event: EventSummary;
      try {
        event = parseEventSummary(JSON.parse(message.data));
      } catch (error) {
        console.error('Skipping invalid message from /api/events/stream', error);
        return;
      }
      queryClient.setQueryData(eventsQueryOptions().queryKey, (current: EventSummary[] = []) =>
        current.some(({ id }) => id === event.id) ? current : [event, ...current]
      );
    });
    return () => source.close();
  }, [queryClient]);
  ```
- No `useMemo` or `useCallback` on suspicion; only where a measurement shows the need.
- State shared by several components moves up first, then into a context. No global state
  library.

## Tests
- Render in the browser with `render` from `vitest-browser-react`, in
  `<name>.browser.test.tsx` next to the component.
- Find elements as a user does: by role and accessible name. No CSS selectors, no test IDs.
- Assert with `await expect.element(locator)`; it retries until the DOM has updated.
  `toHaveTextContent` matches the whole text exactly (also with a regex); for part of the text
  use `toMatchTextContent`.
- Give a region a name so tests can find it: `<section aria-label="Details">`.
- Stub `fetch` and `EventSource` with `vi.stubGlobal`, never the hooks. A fake `EventSource`
  needs `addEventListener` and `close`. A component that uses
  Query gets a fresh `QueryClient` per test with `retry: false`.

## Before saying "done"
In `ciba-dashboard/frontend`, show the output of `pnpm lint`, `pnpm check`, `pnpm test` and
`pnpm build`. If you cannot run one, say so.

## Common mistakes
| Mistake | Fix |
|---|---|
| Derived value in `useState` + `useEffect` | Compute during render |
| `fetch` in `useEffect` | `useQuery` / route loader |
| `useState` for filter or selection | Search param |
| `JSON.parse(data) as T` in a stream handler | Parse function from `src/api/` |
| `useEffect` without cleanup | Return the cleanup |
| `key={index}` | Stable ID |
