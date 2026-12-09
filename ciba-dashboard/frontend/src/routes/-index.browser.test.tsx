import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { createMemoryHistory, createRouter, RouterProvider } from '@tanstack/react-router';
import { afterEach, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-react';
import { routeTree } from '../routeTree.gen';

afterEach(() => {
  vi.unstubAllGlobals();
});

it('counts the clicks on the button', async () => {
  // given
  vi.stubGlobal(
    'fetch',
    vi.fn<typeof fetch>(async () =>
      Response.json({ id: '42', username: 'jdoe', firstName: 'John', lastName: 'Doe' })
    )
  );
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  const router = createRouter({
    routeTree,
    context: { queryClient },
    history: createMemoryHistory({ initialEntries: ['/'] })
  });
  const screen = await render(
    <QueryClientProvider client={queryClient}>
      <RouterProvider router={router} />
    </QueryClientProvider>
  );
  const button = screen.getByRole('button');

  // when
  await button.click();
  await button.click();

  // then
  await expect.element(button).toHaveTextContent('Geklickt: 2');
});
