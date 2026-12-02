/** Пока каталог грузится - каркас списка, а не пустой экран. */
export default function Loading() {
  return (
    <main className="mx-auto w-full max-w-3xl px-6 py-10" aria-busy="true">
      <div className="h-9 w-56 animate-pulse rounded-xl bg-surface-muted" />
      <div className="mt-4 h-5 w-80 max-w-full animate-pulse rounded-xl bg-surface-muted" />
      <ul className="mt-10 flex flex-col gap-4">
        {[0, 1, 2].map((i) => (
          <li key={i} className="h-32 animate-pulse rounded-2xl bg-surface-muted" />
        ))}
      </ul>
    </main>
  );
}
