import { expect, it } from 'vitest';
import { render } from 'vitest-browser-react';
import { HomePage } from './home-page';

it('shows the greeting', async () => {
  // given
  const screen = await render(<HomePage />);

  // then
  await expect.element(screen.getByRole('heading', { name: 'Hallo Welt' })).toBeVisible();
});

it('counts the clicks on the button', async () => {
  // given
  const screen = await render(<HomePage />);
  const button = screen.getByRole('button');

  // when
  await button.click();
  await button.click();

  // then
  await expect.element(button).toHaveTextContent('Geklickt: 2');
});
