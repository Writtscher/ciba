import ChevronLeftIcon from '@mui/icons-material/ChevronLeft';
import ChevronRightIcon from '@mui/icons-material/ChevronRight';
import MenuIcon from '@mui/icons-material/Menu';
import AppBar from '@mui/material/AppBar';
import Box from '@mui/material/Box';
import IconButton from '@mui/material/IconButton';
import Toolbar from '@mui/material/Toolbar';
import { UserMenu } from '@/components/layout/user-menu';

type Props = {
  firstName: string;
  lastName: string;
  email: string;
  menuButton: 'menu' | 'collapse' | 'expand';
  onMenuClick: () => void;
};

const MENU_BUTTONS = {
  menu: { label: 'Menü umschalten', icon: <MenuIcon /> },
  collapse: { label: 'Navigation minimieren', icon: <ChevronLeftIcon /> },
  expand: { label: 'Navigation maximieren', icon: <ChevronRightIcon /> }
};

export function TopBar({ firstName, lastName, email, menuButton, onMenuClick }: Props) {
  const { label, icon } = MENU_BUTTONS[menuButton];

  return (
    <AppBar position="static" elevation={0} sx={{ bgcolor: 'background.default' }}>
      <Toolbar>
        <IconButton edge="start" aria-label={label} onClick={onMenuClick}>
          {icon}
        </IconButton>
        <Box sx={{ flexGrow: 1 }} />
        <UserMenu firstName={firstName} lastName={lastName} email={email} />
      </Toolbar>
    </AppBar>
  );
}
