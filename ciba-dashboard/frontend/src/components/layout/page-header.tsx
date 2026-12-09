import Box from '@mui/material/Box';
import Breadcrumbs from '@mui/material/Breadcrumbs';
import Typography from '@mui/material/Typography';

type Props = { title: string; breadcrumbs: string[] };

export function PageHeader({ title, breadcrumbs }: Props) {
  return (
    <Box
      sx={{
        display: 'flex',
        flexWrap: 'wrap',
        alignItems: 'center',
        justifyContent: 'space-between',
        gap: 1,
        mb: 3
      }}
    >
      <Typography variant="h4" component="h1">
        {title}
      </Typography>
      <Breadcrumbs aria-label="Breadcrumb">
        {breadcrumbs.map((crumb) => (
          <Typography key={crumb} color="text.secondary">
            {crumb}
          </Typography>
        ))}
      </Breadcrumbs>
    </Box>
  );
}
