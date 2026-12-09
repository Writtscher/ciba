import DashboardIcon from '@mui/icons-material/Dashboard';
import type { QueryClient } from '@tanstack/react-query';
import { useSuspenseQuery } from '@tanstack/react-query';
import { createRootRouteWithContext, Outlet } from '@tanstack/react-router';
import { AppLayout } from '@/components/layout/app-layout';
import type { NavItem } from '@/components/layout/sidebar-nav';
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
    <AppLayout
      title="CIBA Dashboard"
      navItems={NAV_ITEMS}
      userName={`${me.firstName} ${me.lastName}`}
    >
      <Outlet />
    </AppLayout>
  );
}
