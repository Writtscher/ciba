import HubIcon from '@mui/icons-material/Hub';
import MenuIcon from '@mui/icons-material/Menu';
import AppBar from '@mui/material/AppBar';
import Box from '@mui/material/Box';
import IconButton from '@mui/material/IconButton';
import Toolbar from '@mui/material/Toolbar';
import Typography from '@mui/material/Typography';
import { UserMenu } from '@/components/layout/user-menu';

type Props = {
  title: string;
  firstName: string;
  lastName: string;
  username: string;
  onMenuClick: () => void;
};

export function TopBar({ title, firstName, lastName, username, onMenuClick }: Props) {
  return (
    <AppBar
      position="fixed"
      sx={{ bgcolor: 'background.default', zIndex: (theme) => theme.zIndex.drawer + 1 }}
    >
      <Toolbar>
        <IconButton edge="start" aria-label="Menü umschalten" onClick={onMenuClick}>
          <MenuIcon />
        </IconButton>
        <HubIcon color="primary" sx={{ ml: 1, mr: 1.5, fontSize: 32 }} />
        <Typography variant="h6" component="span">
          {title}
        </Typography>
        <Box sx={{ flexGrow: 1 }} />
        <UserMenu firstName={firstName} lastName={lastName} username={username} />
      </Toolbar>
    </AppBar>
  );
}
