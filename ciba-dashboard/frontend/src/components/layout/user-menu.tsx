import CloseIcon from '@mui/icons-material/Close';
import LogoutIcon from '@mui/icons-material/Logout';
import ManageAccountsIcon from '@mui/icons-material/ManageAccounts';
import Avatar from '@mui/material/Avatar';
import Box from '@mui/material/Box';
import IconButton from '@mui/material/IconButton';
import List from '@mui/material/List';
import ListItemButton from '@mui/material/ListItemButton';
import ListItemIcon from '@mui/material/ListItemIcon';
import ListItemText from '@mui/material/ListItemText';
import Popover from '@mui/material/Popover';
import Typography from '@mui/material/Typography';
import { createLink } from '@tanstack/react-router';
import { useState } from 'react';

const ListItemLink = createLink(ListItemButton);

type Props = { firstName: string; lastName: string; email: string };

export function UserMenu({ firstName, lastName, email }: Props) {
  const [anchor, setAnchor] = useState<HTMLElement | null>(null);
  const fullName = `${firstName} ${lastName}`;
  const initial = firstName.charAt(0);
  const close = () => setAnchor(null);

  return (
    <>
      <IconButton
        aria-label={`Benutzermenü ${fullName}`}
        aria-haspopup="dialog"
        aria-expanded={anchor !== null}
        onClick={(event) => setAnchor(event.currentTarget)}
      >
        <Avatar sx={{ width: 32, height: 32 }}>{initial}</Avatar>
      </IconButton>
      <Popover
        open={anchor !== null}
        anchorEl={anchor}
        onClose={close}
        anchorOrigin={{ vertical: 'bottom', horizontal: 'right' }}
        transformOrigin={{ vertical: 'top', horizontal: 'right' }}
        slotProps={{
          paper: {
            role: 'dialog',
            'aria-label': 'Benutzermenü',
            sx: { width: 360, borderRadius: '28px', bgcolor: 'background.default', p: 1.5 }
          }
        }}
      >
        <Box sx={{ display: 'flex', justifyContent: 'flex-end' }}>
          <IconButton aria-label="Schließen" onClick={close}>
            <CloseIcon />
          </IconButton>
        </Box>
        <Box sx={{ bgcolor: 'background.paper', borderRadius: '20px', overflow: 'hidden' }}>
          <Box sx={{ display: 'flex', alignItems: 'center', gap: 2, p: 2 }}>
            <Avatar sx={{ width: 56, height: 56, fontSize: 28 }}>{initial}</Avatar>
            <Box sx={{ minWidth: 0 }}>
              <Typography variant="h6" component="p" noWrap>
                {fullName}
              </Typography>
              <Typography variant="body2" color="text.secondary" noWrap>
                {email}
              </Typography>
            </Box>
          </Box>
          <List disablePadding sx={{ borderTop: 1, borderColor: 'divider' }}>
            <ListItemLink to="/me" onClick={close} sx={{ py: 1.5 }}>
              <ListItemIcon>
                <ManageAccountsIcon />
              </ListItemIcon>
              <ListItemText primary="Konto verwalten" />
            </ListItemLink>
            <ListItemButton disabled sx={{ py: 1.5, borderTop: 1, borderColor: 'divider' }}>
              <ListItemIcon>
                <LogoutIcon />
              </ListItemIcon>
              <ListItemText primary="Abmelden" />
            </ListItemButton>
          </List>
        </Box>
      </Popover>
    </>
  );
}
