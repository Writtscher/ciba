import { expect, it } from 'vitest';
import { render } from 'vitest-browser-svelte';
import Page from './+page.svelte';

it('shows the greeting', async () => {
  // given
  const screen = await render(Page);

  // then
  await expect.element(screen.getByRole('heading', { name: 'Hallo Welt' })).toBeVisible();
});

it('counts the clicks on the button', async () => {
  // given
  const screen = await render(Page);
  const button = screen.getByRole('button');

  // when
  await button.click();
  await button.click();

  // then
  await expect.element(button).toHaveTextContent('Geklickt: 2');
});
