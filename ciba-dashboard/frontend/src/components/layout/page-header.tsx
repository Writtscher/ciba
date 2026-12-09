import Typography from '@mui/material/Typography';

type Props = { title: string };

export function PageHeader({ title }: Props) {
  return (
    <Typography variant="h5" component="h1" sx={{ mb: 3 }}>
      {title}
    </Typography>
  );
}
