export async function enableMocking(): Promise<void> {
  if (import.meta.env.MODE !== 'mocked') return;
  const { worker } = await import('./browser');
  await worker.start({ onUnhandledFrame: 'bypass' });
}
