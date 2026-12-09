import { createFileRoute } from '@tanstack/react-router';
import { useState } from 'react';

export const Route = createFileRoute('/')({ component: HomePage });

function HomePage() {
  const [count, setCount] = useState(0);

  return (
    <>
      <h1>Hallo Welt</h1>
      <button onClick={() => setCount((current) => current + 1)}>Geklickt: {count}</button>
    </>
  );
}
