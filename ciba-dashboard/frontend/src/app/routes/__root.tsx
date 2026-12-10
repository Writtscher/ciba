import DashboardIcon from '@mui/icons-material/Dashboard';
import type { QueryClient } from '@tanstack/react-query';
import { useSuspenseQuery } from '@tanstack/react-query';
import { createRootRouteWithContext, Outlet } from '@tanstack/react-router';
import { AppLayout } from '@/components/layout/app-layout';
import { type NavItem, SidebarNav } from '@/components/layout/sidebar-nav';
import { type Me, meQueryOptions } from '@/features/auth/api/me';

type RouterContext = { queryClient: QueryClient };

const NAV_ITEMS: NavItem[] = [{ label: 'Dashboard', icon: <DashboardIcon />, to: '/' }];

export const Route = createRootRouteWithContext<RouterContext>()({
  loader: ({ context }): Promise<Me> =>
    context.queryClient.query({ ...meQueryOptions(), staleTime: 'static' }),
  component: RootLayout
});

function RootLayout() {
  const { data: me } = useSuspenseQuery(meQueryOptions());

  return (
    <AppLayout title="CIBA Dashboard" sidebar={<SidebarNav items={NAV_ITEMS} />} user={me}>
      <Outlet />
    </AppLayout>
  );
}
