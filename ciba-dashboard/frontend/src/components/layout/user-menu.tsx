import Avatar from '@mui/material/Avatar';
import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import ButtonBase from '@mui/material/ButtonBase';
import Divider from '@mui/material/Divider';
import Popover from '@mui/material/Popover';
import Typography from '@mui/material/Typography';
import { createLink } from '@tanstack/react-router';
import { useState } from 'react';

const ButtonLink = createLink(Button);

type Props = { firstName: string; lastName: string; username: string };

export function UserMenu({ firstName, lastName, username }: Props) {
  const [anchor, setAnchor] = useState<HTMLElement | null>(null);
  const fullName = `${firstName} ${lastName}`;
  const close = () => setAnchor(null);

  return (
    <>
      <ButtonBase
        aria-haspopup="dialog"
        aria-expanded={anchor !== null}
        onClick={(event) => setAnchor(event.currentTarget)}
        sx={{ borderRadius: 1, px: 1, py: 0.5 }}
      >
        <Avatar sx={{ width: 32, height: 32, mr: 1 }} />
        <Typography>{fullName}</Typography>
      </ButtonBase>
      <Popover
        open={anchor !== null}
        anchorEl={anchor}
        onClose={close}
        anchorOrigin={{ vertical: 'bottom', horizontal: 'right' }}
        transformOrigin={{ vertical: 'top', horizontal: 'right' }}
        slotProps={{ paper: { role: 'dialog', 'aria-label': 'Benutzermenü', sx: { width: 280 } } }}
      >
        <Box
          sx={{
            bgcolor: 'primary.main',
            color: 'primary.contrastText',
            p: 2,
            textAlign: 'center'
          }}
        >
          <Avatar sx={{ width: 80, height: 80, mx: 'auto', mb: 1 }} />
          <Typography variant="h6" component="p">
            {fullName}
          </Typography>
          <Typography variant="body2">{username}</Typography>
        </Box>
        <Divider />
        <Box sx={{ display: 'flex', justifyContent: 'space-between', p: 2 }}>
          <ButtonLink to="/me" variant="outlined" onClick={close}>
            Profil
          </ButtonLink>
          <Button variant="outlined" color="error" disabled>
            Abmelden
          </Button>
        </Box>
      </Popover>
    </>
  );
}
