import type { QueryClient } from '@tanstack/react-query';
import { createRootRouteWithContext, Outlet } from '@tanstack/react-router';
import { type Me, meQueryOptions } from '../../features/auth/api/me';

type RouterContext = { queryClient: QueryClient };

export const Route = createRootRouteWithContext<RouterContext>()({
  loader: ({ context }): Promise<Me> =>
    context.queryClient.query({ ...meQueryOptions(), staleTime: 'static' }),
  component: Outlet
});
