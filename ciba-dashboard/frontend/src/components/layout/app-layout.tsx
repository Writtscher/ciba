import Box from '@mui/material/Box';
import Paper from '@mui/material/Paper';
import useMediaQuery from '@mui/material/useMediaQuery';
import { useTheme } from '@mui/material/styles';
import { type ReactNode, useState } from 'react';
import { Sidebar } from '@/components/layout/sidebar';
import type { NavItem } from '@/components/layout/sidebar-nav';
import { TopBar } from '@/components/layout/top-bar';

type User = { firstName: string; lastName: string; email: string };

type Props = { navItems: NavItem[]; user: User; children: ReactNode };

export function AppLayout({ navItems, user, children }: Props) {
  const theme = useTheme();
  const isDesktop = useMediaQuery(theme.breakpoints.up('md'));
  const [mini, setMini] = useState(false);
  const [mobileOpen, setMobileOpen] = useState(false);

  const toggleSidebar = () =>
    isDesktop ? setMini((current) => !current) : setMobileOpen((open) => !open);
  const collapseOrExpand = mini ? 'expand' : 'collapse';

  return (
    <Box sx={{ display: 'flex', minHeight: '100vh' }}>
      <Sidebar
        navItems={navItems}
        variant={isDesktop ? 'permanent' : 'temporary'}
        open={isDesktop || mobileOpen}
        mini={isDesktop && mini}
        onClose={() => setMobileOpen(false)}
      />
      <Box
        sx={{ flexGrow: 1, minWidth: 0, display: 'flex', flexDirection: 'column', pr: 2, pb: 2 }}
      >
        <TopBar
          firstName={user.firstName}
          lastName={user.lastName}
          email={user.email}
          menuButton={isDesktop ? collapseOrExpand : 'menu'}
          onMenuClick={toggleSidebar}
        />
        <Paper
          component="main"
          elevation={0}
          sx={{ flexGrow: 1, borderRadius: '16px', p: 3, ml: { xs: 2, md: 0 } }}
        >
          {children}
        </Paper>
      </Box>
    </Box>
  );
}
