import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { createMemoryHistory, createRouter, RouterProvider } from '@tanstack/react-router';
import { afterEach, expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-react';
import { routeTree } from '@/app/routeTree.gen';

afterEach(async () => {
  vi.unstubAllGlobals();
  await page.viewport(414, 896);
});

it('loads the current user on every page', async () => {
  // given
  const fetchMock = vi.fn<typeof fetch>(async () =>
    Response.json({
      id: '42',
      username: 'jdoe',
      email: 'john.doe@example.com',
      firstName: 'John',
      lastName: 'Doe'
    })
  );
  vi.stubGlobal('fetch', fetchMock);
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
  await expect.element(screen.getByRole('button', { name: 'Benutzermenü John Doe' })).toBeVisible();
  expect(fetchMock).toHaveBeenCalledWith('/api/me');
});

it('opens the navigation from the menu button', async () => {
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

  const screen = await render(
    <QueryClientProvider client={queryClient}>
      <RouterProvider router={router} />
    </QueryClientProvider>
  );

  // when
  await screen.getByRole('button', { name: 'Menü umschalten' }).click();

  // then
  const nav = screen.getByRole('navigation', { name: 'Hauptnavigation' });
  await expect.element(nav.getByRole('link', { name: 'Startseite' })).toBeVisible();
});

it('minimizes and expands the navigation on desktop', async () => {
  // given
  await page.viewport(1280, 800);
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
  const screen = await render(
    <QueryClientProvider client={queryClient}>
      <RouterProvider router={router} />
    </QueryClientProvider>
  );
  const nav = screen.getByRole('navigation', { name: 'Hauptnavigation' });
  await expect.element(nav.getByText('Startseite')).toBeVisible();

  // when
  await screen.getByRole('button', { name: 'Navigation minimieren' }).click();

  // then
  await expect.element(nav.getByText('Startseite')).not.toBeInTheDocument();
  await expect.element(nav.getByRole('link', { name: 'Startseite' })).toBeVisible();

  // when
  await screen.getByRole('button', { name: 'Navigation maximieren' }).click();

  // then
  await expect.element(nav.getByText('Startseite')).toBeVisible();
});

it('opens the user menu with a link to the profile', async () => {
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
  const screen = await render(
    <QueryClientProvider client={queryClient}>
      <RouterProvider router={router} />
    </QueryClientProvider>
  );

  // when
  await screen.getByRole('button', { name: 'Benutzermenü John Doe' }).click();
  await screen
    .getByRole('dialog', { name: 'Benutzermenü' })
    .getByRole('link', { name: 'Konto verwalten' })
    .click();

  // then
  await expect.element(screen.getByRole('heading', { level: 1, name: 'Profil' })).toBeVisible();
  expect(router.state.location.pathname).toBe('/me');
});
