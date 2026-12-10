import Drawer from '@mui/material/Drawer';
import Toolbar from '@mui/material/Toolbar';
import type { ReactNode } from 'react';
import { SidebarContext } from '@/components/layout/sidebar-context';

const SIDEBAR_WIDTH = 256;

type Props = {
  variant: 'persistent' | 'temporary';
  open: boolean;
  onClose: () => void;
  children: ReactNode;
};

export function Sidebar({ variant, open, onClose, children }: Props) {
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
      <SidebarContext value={{ close: onClose }}>{children}</SidebarContext>
    </Drawer>
  );
}
