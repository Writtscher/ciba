import List from '@mui/material/List';
import ListItemButton from '@mui/material/ListItemButton';
import ListItemIcon from '@mui/material/ListItemIcon';
import ListItemText from '@mui/material/ListItemText';
import { alpha } from '@mui/material/styles';
import { createLink, type LinkProps } from '@tanstack/react-router';
import type { ReactNode } from 'react';
import { useSidebar } from '@/components/layout/sidebar-context';

export type NavItem = { label: string; icon: ReactNode; to: LinkProps['to'] };

const ListItemLink = createLink(ListItemButton);

type Props = { items: NavItem[] };

export function SidebarNav({ items }: Props) {
  const { close } = useSidebar();

  return (
    <nav aria-label="Hauptnavigation">
      <List>
        {items.map(({ label, icon, to }) => (
          <ListItemLink
            key={label}
            to={to}
            activeOptions={{ exact: true }}
            activeProps={{ selected: true }}
            onClick={close}
            sx={{
              borderRadius: 999,
              mx: 1.5,
              '&.Mui-selected, &.Mui-selected:hover': {
                bgcolor: (theme) => alpha(theme.palette.primary.main, 0.16)
              }
            }}
          >
            <ListItemIcon>{icon}</ListItemIcon>
            <ListItemText primary={label} />
          </ListItemLink>
        ))}
      </List>
    </nav>
  );
}
