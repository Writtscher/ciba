import { http, HttpResponse } from 'msw';
import type { Me } from '@/features/auth/api/me';

const me: Me = {
  id: '6f1c2a3e-8b4d-4e5f-9a1b-2c3d4e5f6a7b',
  username: 'max.mustermann',
  email: 'max.mustermann@example.com',
  firstName: 'Max',
  lastName: 'Mustermann'
};

export const handlers = [http.get('/api/me', () => HttpResponse.json(me))];
