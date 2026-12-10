import { queryOptions } from '@tanstack/react-query';
import { z } from 'zod';

export const meSchema = z.object({
  id: z.string(),
  username: z.string(),
  email: z.string(),
  firstName: z.string(),
  lastName: z.string()
});

export type Me = z.infer<typeof meSchema>;

export async function fetchMe(): Promise<Me> {
  const response = await fetch('/api/me');
  if (!response.ok) throw new Error(`GET /api/me: ${response.status}`);
  const body: unknown = await response.json();
  return meSchema.parse(body);
}

export const meQueryOptions = () => queryOptions({ queryKey: ['me'], queryFn: fetchMe });
