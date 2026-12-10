import Typography from '@mui/material/Typography';
import { useSuspenseQuery } from '@tanstack/react-query';
import { createFileRoute } from '@tanstack/react-router';
import { ContentCard } from '@/components/content-card';
import { PageHeader } from '@/components/layout/page-header';
import { meQueryOptions } from '@/features/auth/api/me';

export const Route = createFileRoute('/me')({ component: ProfilePage });

function ProfilePage() {
  const { data: me } = useSuspenseQuery(meQueryOptions());

  return (
    <>
      <PageHeader title="Profil" />
      <ContentCard title="Profil">
        <Typography>
          {me.firstName} {me.lastName}
        </Typography>
        <Typography color="text.secondary">{me.username}</Typography>
        <Typography color="text.secondary">{me.email}</Typography>
      </ContentCard>
    </>
  );
}
