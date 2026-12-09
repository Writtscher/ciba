---
name: react-conventions
description: Use when writing, changing or reviewing React components or hooks, including state, effects, event streams (EventSource, WebSocket) and component tests.
---

# React Conventions

General rules for React function components with TypeScript. Where the project fixes folders,
file names or tools, its `AGENTS.md` wins. These rules apply to code you write or change. Do
not rewrite existing code only to follow them.

**REQUIRED:** Load `ts-conventions` (types, errors, tests) and, for routes or server data,
`tanstack-conventions`.

## Components
- Function components only. Props have a `Props` type; no `React.FC`:

  ```tsx
  type Props = { events: EventSummary[]; onSelect: (id: string) => void };

  export function EventTable({ events, onSelect }: Props) {
  ```
- One exported component per file, named like the file. Split a component when it no longer
  fits on one screen.
- Children report to their parent through `on…` callback props.
- `key` is a stable ID from the data, never the array index.
- From React 19 on, `ref` is a normal prop; no new `forwardRef`.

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
  `useState`. `useState` is for what may get lost on reload: an open dropdown, the text of an
  unsaved input.
- **Server data comes from a data-fetching library (TanStack Query), never from `fetch` in
  `useEffect`** — also for data loaded later on the page:

  | Case | Use |
  |---|---|
  | Part of the page loads after the first render | `useQuery` in that component |
  | Load on click, expand or when a filter is set | `useQuery({ ...options, enabled: open })` |
  | "Load more", infinite scroll | `useInfiniteQuery` |
  | Reload regularly | `refetchInterval` |
- `useEffect` only synchronises with something outside React (`EventSource`, WebSocket, timers,
  DOM APIs) and always returns its cleanup. A stream writes into the query cache; parse each
  message with the resource's parse function, never `JSON.parse(...) as T`. An invalid message
  is logged with context and skipped, so the stream keeps running. Listen with
  `addEventListener`, not `onmessage =` (oxlint `unicorn/prefer-add-event-listener`):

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
- State shared by several components moves up first, then into a context, before a global
  state library is considered.

## Tests
- Render components in a real browser (for example Vitest browser mode), not in jsdom.
- Find elements as a user does: by role and accessible name. No CSS selectors, no test IDs.
  Give a region a name so it can be found: `<section aria-label="Details">`.
- Use assertions that retry until the DOM has updated (`await expect.element(locator)`); never
  wait with timers. In Vitest browser mode, `toHaveTextContent` matches the whole text; for part
  of the text use `toMatchTextContent`.
- Stub `fetch`, `EventSource` and other browser APIs at the boundary, never the hooks. A fake
  `EventSource` needs `addEventListener` and `close`. A component that uses Query gets a fresh
  `QueryClient` per test with `retry: false`.

## Common mistakes
| Mistake | Fix |
|---|---|
| Derived value in `useState` + `useEffect` | Compute during render |
| `fetch` in `useEffect` | `useQuery` / route loader |
| `useState` for filter or selection | Search param |
| `JSON.parse(data) as T` in a stream handler | The resource's parse function |
| `useEffect` without cleanup | Return the cleanup |
| `key={index}` | Stable ID |
