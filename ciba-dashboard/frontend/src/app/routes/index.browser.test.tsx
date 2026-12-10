import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { createMemoryHistory, createRouter, RouterProvider } from '@tanstack/react-router';
import { afterEach, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-react';
import { routeTree } from '@/app/routeTree.gen';

afterEach(() => {
  vi.unstubAllGlobals();
});

it('shows the current user', async () => {
  // given
  vi.stubGlobal(
    'fetch',
    vi.fn<typeof fetch>(async () =>
      Response.json({
        id: '42',
        username: 'jdoe',
        email: 'john.doe@example.com',
        firstName: 'John',
        lastName: 'Doe'
      })
    )
  );
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  const router = createRouter({
    routeTree,
    context: { queryClient },
    history: createMemoryHistory({ initialEntries: ['/'] })
  });

  // when
  const screen = await render(
    <QueryClientProvider client={queryClient}>
      <RouterProvider router={router} />
    </QueryClientProvider>
  );

  // then
  await expect.element(screen.getByRole('heading', { level: 1, name: 'Dashboard' })).toBeVisible();
  const user = screen.getByRole('region', { name: 'Benutzer' });
  await expect.element(user.getByText('jdoe')).toBeVisible();
  await expect.element(user.getByText('John')).toBeVisible();
  await expect.element(user.getByText('Doe', { exact: true })).toBeVisible();
  await expect.element(screen.getByRole('region', { name: 'Kennzahl 1' })).toBeVisible();
});
