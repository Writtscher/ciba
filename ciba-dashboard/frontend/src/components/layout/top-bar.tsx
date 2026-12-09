import MenuIcon from '@mui/icons-material/Menu';
import AppBar from '@mui/material/AppBar';
import Box from '@mui/material/Box';
import IconButton from '@mui/material/IconButton';
import Toolbar from '@mui/material/Toolbar';
import { UserMenu } from '@/components/layout/user-menu';

type Props = { firstName: string; lastName: string; username: string; onMenuClick: () => void };

export function TopBar({ firstName, lastName, username, onMenuClick }: Props) {
  return (
    <AppBar position="fixed" sx={{ zIndex: (theme) => theme.zIndex.drawer + 1 }}>
      <Toolbar>
        <IconButton color="inherit" edge="start" aria-label="Menü umschalten" onClick={onMenuClick}>
          <MenuIcon />
        </IconButton>
        <Box sx={{ flexGrow: 1 }} />
        <UserMenu firstName={firstName} lastName={lastName} username={username} />
      </Toolbar>
    </AppBar>
  );
}
