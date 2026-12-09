import Card from '@mui/material/Card';
import CardContent from '@mui/material/CardContent';
import Typography from '@mui/material/Typography';
import type { ReactNode } from 'react';

type Props = { label: string; value: string; icon: ReactNode };

export function StatTile({ label, value, icon }: Props) {
  return (
    <Card component="section" aria-label={label}>
      <CardContent sx={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
        <div>
          <Typography variant="h4" component="p">
            {value}
          </Typography>
          <Typography>{label}</Typography>
        </div>
        {icon}
      </CardContent>
    </Card>
  );
}
