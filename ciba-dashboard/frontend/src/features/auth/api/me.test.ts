import { afterEach, expect, it, vi } from 'vitest';
import { fetchMe } from './me';

const me = {
  id: '42',
  username: 'jdoe',
  email: 'john.doe@example.com',
  firstName: 'John',
  lastName: 'Doe'
};

afterEach(() => {
  vi.unstubAllGlobals();
});

it('returns the current user', async () => {
  // given
  vi.stubGlobal(
    'fetch',
    vi.fn<typeof fetch>(async () => Response.json(me))
  );

  // when
  const result = await fetchMe();

  // then
  expect(result).toEqual(me);
});

it('throws on an HTTP error', async () => {
  // given
  vi.stubGlobal(
    'fetch',
    vi.fn<typeof fetch>(async () => new Response(null, { status: 401 }))
  );

  // when / then
  await expect(fetchMe()).rejects.toThrow('GET /api/me: 401');
});

it('throws on an invalid body', async () => {
  // given
  vi.stubGlobal(
    'fetch',
    vi.fn<typeof fetch>(async () => Response.json({ id: '42' }))
  );

  // when / then
  await expect(fetchMe()).rejects.toThrow('Invalid input');
});
