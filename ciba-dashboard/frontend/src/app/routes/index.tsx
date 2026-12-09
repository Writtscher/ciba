import BarChart from '@mui/icons-material/BarChart';
import PersonAdd from '@mui/icons-material/PersonAdd';
import PieChart from '@mui/icons-material/PieChart';
import ShoppingCart from '@mui/icons-material/ShoppingCart';
import Grid from '@mui/material/Grid';
import Typography from '@mui/material/Typography';
import { useSuspenseQuery } from '@tanstack/react-query';
import { createFileRoute } from '@tanstack/react-router';
import { ContentCard } from '@/components/content-card';
import { PageHeader } from '@/components/layout/page-header';
import { StatTile } from '@/components/stat-tile';
import { meQueryOptions } from '@/features/auth/api/me';

export const Route = createFileRoute('/')({ component: HomePage });

const ICON_SX = { fontSize: 56, opacity: 0.3 };

const TILES = [
  { label: 'Kennzahl 1', value: '0', icon: <ShoppingCart sx={ICON_SX} /> },
  { label: 'Kennzahl 2', value: '0', icon: <BarChart sx={ICON_SX} /> },
  { label: 'Kennzahl 3', value: '0', icon: <PersonAdd sx={ICON_SX} /> },
  { label: 'Kennzahl 4', value: '0', icon: <PieChart sx={ICON_SX} /> }
];

function HomePage() {
  const { data: me } = useSuspenseQuery(meQueryOptions());

  return (
    <>
      <PageHeader title="Dashboard" breadcrumbs={['Home', 'Dashboard']} />
      <Grid container spacing={3}>
        {TILES.map(({ label, value, icon }) => (
          <Grid key={label} size={{ xs: 12, sm: 6, lg: 3 }}>
            <StatTile label={label} value={value} icon={icon} />
          </Grid>
        ))}
        <Grid size={{ xs: 12, lg: 8 }}>
          <ContentCard title="Inhalt">
            <Typography color="text.secondary">Platzhalter</Typography>
          </ContentCard>
        </Grid>
        <Grid size={{ xs: 12, lg: 4 }}>
          <ContentCard title="Benutzer">
            <dl>
              <dt>ID</dt>
              <dd>{me.id}</dd>
              <dt>Username</dt>
              <dd>{me.username}</dd>
              <dt>Vorname</dt>
              <dd>{me.firstName}</dd>
              <dt>Nachname</dt>
              <dd>{me.lastName}</dd>
            </dl>
          </ContentCard>
        </Grid>
      </Grid>
    </>
  );
}
