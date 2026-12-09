import { useSuspenseQuery } from '@tanstack/react-query';
import { createFileRoute } from '@tanstack/react-router';
import { meQueryOptions } from '../../features/auth/api/me';

export const Route = createFileRoute('/')({ component: HomePage });

function HomePage() {
  const { data: me } = useSuspenseQuery(meQueryOptions());

  return (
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
  );
}
