import Drawer from '@mui/material/Drawer';
import CurrencyBitcoinIcon from '@mui/icons-material/CurrencyBitcoin';
import Toolbar from '@mui/material/Toolbar';
import Typography from '@mui/material/Typography';
import { type NavItem, SidebarNav } from '@/components/layout/sidebar-nav';

const SIDEBAR_WIDTH = 256;
const SIDEBAR_MINI_WIDTH = 72;

type Props = {
  navItems: NavItem[];
  variant: 'permanent' | 'temporary';
  open: boolean;
  mini: boolean;
  onClose: () => void;
};

export function Sidebar({ navItems, variant, open, mini, onClose }: Props) {
  const width = mini ? SIDEBAR_MINI_WIDTH : SIDEBAR_WIDTH;

  return (
    <Drawer
      variant={variant}
      open={open}
      onClose={onClose}
      sx={{
        width: variant === 'permanent' ? width : 0,
        flexShrink: 0,
        transition: (theme) => theme.transitions.create('width'),
        '& .MuiDrawer-paper': {
          width,
          boxSizing: 'border-box',
          border: 'none',
          bgcolor: 'background.default',
          overflowX: 'hidden',
          transition: (theme) => theme.transitions.create('width')
        }
      }}
    >
      <Toolbar sx={mini ? { justifyContent: 'center', px: 0 } : { px: 3 }}>
        <CurrencyBitcoinIcon aria-label="Ciba" sx={{ fontSize: 32, color: '#FFC107' }} />
        {!mini && (
          <Typography variant="h6" component="span" sx={{ ml: 1.5 }}>
            Ciba
          </Typography>
        )}
      </Toolbar>
      <SidebarNav items={navItems} mini={mini} onNavigate={onClose} />
    </Drawer>
  );
}
