"use client";

export default function FeedError({ reset }: { reset: () => void }) {
  return (
    <main role="alert" className="p-8">
      <h1>We couldn’t load this page.</h1>
      <p>Check that the local API is running or try a shorter search.</p>
      <button type="button" onClick={reset}>Try again</button>
    </main>
  );
}
