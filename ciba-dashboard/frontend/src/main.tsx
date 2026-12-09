import { StrictMode } from 'react';
import { createRoot } from 'react-dom/client';
import { App } from '@/app';
import { enableMocking } from '@/testing/mocks';

const root = document.getElementById('root');
if (!root) {
  throw new Error('Element #root is missing in index.html');
}

await enableMocking();

createRoot(root).render(
  <StrictMode>
    <App />
  </StrictMode>
);
