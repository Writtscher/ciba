import Box from '@mui/material/Box';
import Paper from '@mui/material/Paper';
import Toolbar from '@mui/material/Toolbar';
import useMediaQuery from '@mui/material/useMediaQuery';
import { useTheme } from '@mui/material/styles';
import { type ReactNode, useState } from 'react';
import { Sidebar } from '@/components/layout/sidebar';
import type { NavItem } from '@/components/layout/sidebar-nav';
import { TopBar } from '@/components/layout/top-bar';

type User = { firstName: string; lastName: string; username: string };

type Props = { title: string; navItems: NavItem[]; user: User; children: ReactNode };

export function AppLayout({ title, navItems, user, children }: Props) {
  const theme = useTheme();
  const isDesktop = useMediaQuery(theme.breakpoints.up('md'));
  const [desktopOpen, setDesktopOpen] = useState(true);
  const [mobileOpen, setMobileOpen] = useState(false);

  const toggleSidebar = () =>
    isDesktop ? setDesktopOpen((open) => !open) : setMobileOpen((open) => !open);

  return (
    <Box sx={{ display: 'flex', minHeight: '100vh' }}>
      <TopBar
        title={title}
        firstName={user.firstName}
        lastName={user.lastName}
        username={user.username}
        onMenuClick={toggleSidebar}
      />
      <Sidebar
        navItems={navItems}
        variant={isDesktop ? 'persistent' : 'temporary'}
        open={isDesktop ? desktopOpen : mobileOpen}
        onClose={() => setMobileOpen(false)}
      />
      <Box
        component="main"
        sx={{ flexGrow: 1, minWidth: 0, display: 'flex', flexDirection: 'column', pr: 2, pb: 2 }}
      >
        <Toolbar />
        <Paper elevation={0} sx={{ flexGrow: 1, borderRadius: '16px', p: 3, ml: { xs: 2, md: 0 } }}>
          {children}
        </Paper>
      </Box>
    </Box>
  );
}
