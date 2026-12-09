import Drawer from '@mui/material/Drawer';
import Toolbar from '@mui/material/Toolbar';
import Typography from '@mui/material/Typography';
import { type NavItem, SidebarNav } from '@/components/layout/sidebar-nav';

const SIDEBAR_WIDTH = 250;

type Props = {
  title: string;
  navItems: NavItem[];
  variant: 'persistent' | 'temporary';
  open: boolean;
  onClose: () => void;
};

export function Sidebar({ title, navItems, variant, open, onClose }: Props) {
  return (
    <Drawer
      variant={variant}
      open={open}
      onClose={onClose}
      sx={{
        width: open ? SIDEBAR_WIDTH : 0,
        flexShrink: 0,
        '& .MuiDrawer-paper': { width: SIDEBAR_WIDTH, boxSizing: 'border-box' }
      }}
    >
      <Toolbar>
        <Typography variant="h6" component="span">
          {title}
        </Typography>
      </Toolbar>
      <SidebarNav items={navItems} onNavigate={onClose} />
    </Drawer>
  );
}
