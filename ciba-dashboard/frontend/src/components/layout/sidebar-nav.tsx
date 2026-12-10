import List from '@mui/material/List';
import ListItemButton from '@mui/material/ListItemButton';
import ListItemIcon from '@mui/material/ListItemIcon';
import ListItemText from '@mui/material/ListItemText';
import Tooltip from '@mui/material/Tooltip';
import { alpha } from '@mui/material/styles';
import { createLink, type LinkProps } from '@tanstack/react-router';
import type { ReactNode } from 'react';

export type NavItem = { label: string; icon: ReactNode; to: LinkProps['to'] };

const ListItemLink = createLink(ListItemButton);

type Props = { items: NavItem[]; mini: boolean; onNavigate: () => void };

export function SidebarNav({ items, mini, onNavigate }: Props) {
  return (
    <nav aria-label="Hauptnavigation">
      <List>
        {items.map(({ label, icon, to }) => (
          <Tooltip key={label} title={mini ? label : ''} placement="right">
            <ListItemLink
              to={to}
              aria-label={label}
              activeOptions={{ exact: true }}
              activeProps={{ selected: true }}
              onClick={onNavigate}
              sx={{
                borderRadius: 999,
                mx: 1.5,
                ...(mini && { justifyContent: 'center', px: 0 }),
                '&.Mui-selected, &.Mui-selected:hover': {
                  bgcolor: (theme) => alpha(theme.palette.primary.main, 0.16)
                }
              }}
            >
              <ListItemIcon sx={mini ? { minWidth: 0 } : undefined}>{icon}</ListItemIcon>
              {!mini && <ListItemText primary={label} />}
            </ListItemLink>
          </Tooltip>
        ))}
      </List>
    </nav>
  );
}
