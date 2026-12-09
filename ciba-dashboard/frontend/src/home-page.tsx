import { useState } from 'react';

export function HomePage() {
  const [count, setCount] = useState(0);

  return (
    <>
      <h1>Hallo Welt</h1>
      <button onClick={() => setCount((current) => current + 1)}>Geklickt: {count}</button>
    </>
  );
}
