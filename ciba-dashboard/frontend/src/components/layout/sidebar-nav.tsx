import List from '@mui/material/List';
import ListItemButton from '@mui/material/ListItemButton';
import ListItemIcon from '@mui/material/ListItemIcon';
import ListItemText from '@mui/material/ListItemText';
import { createLink, type LinkProps } from '@tanstack/react-router';
import type { ReactNode } from 'react';

export type NavItem = { label: string; icon: ReactNode; to: LinkProps['to'] };

const ListItemLink = createLink(ListItemButton);

type Props = { items: NavItem[]; onNavigate: () => void };

export function SidebarNav({ items, onNavigate }: Props) {
  return (
    <nav aria-label="Hauptnavigation">
      <List>
        {items.map(({ label, icon, to }) => (
          <ListItemLink
            key={label}
            to={to}
            activeOptions={{ exact: true }}
            activeProps={{ selected: true }}
            onClick={onNavigate}
          >
            <ListItemIcon>{icon}</ListItemIcon>
            <ListItemText primary={label} />
          </ListItemLink>
        ))}
      </List>
    </nav>
  );
}
