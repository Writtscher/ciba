import Drawer from '@mui/material/Drawer';
import Toolbar from '@mui/material/Toolbar';
import { type NavItem, SidebarNav } from '@/components/layout/sidebar-nav';

const SIDEBAR_WIDTH = 256;

type Props = {
  navItems: NavItem[];
  variant: 'persistent' | 'temporary';
  open: boolean;
  onClose: () => void;
};

export function Sidebar({ navItems, variant, open, onClose }: Props) {
  return (
    <Drawer
      variant={variant}
      open={open}
      onClose={onClose}
      sx={{
        width: open ? SIDEBAR_WIDTH : 0,
        flexShrink: 0,
        '& .MuiDrawer-paper': {
          width: SIDEBAR_WIDTH,
          boxSizing: 'border-box',
          border: 'none',
          bgcolor: 'background.default'
        }
      }}
    >
      <Toolbar />
      <SidebarNav items={navItems} onNavigate={onClose} />
    </Drawer>
  );
}
