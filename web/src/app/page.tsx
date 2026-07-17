import type { FC } from "react";

const Home: FC = () => {
  return (
    <main className="flex flex-1 flex-col items-center justify-center gap-4 px-6 py-24 text-center">
      <h1 className="text-4xl font-semibold tracking-tight text-zinc-950 dark:text-zinc-50 sm:text-5xl">
        Wiki
      </h1>
      <p className="max-w-md text-lg text-zinc-600 dark:text-zinc-400">
        A self-hostable wiki for keeping your team&apos;s knowledge in one
        place.
      </p>
      <p className="text-sm text-zinc-500 dark:text-zinc-500">
        No pages yet — create one to get started.
      </p>
    </main>
  );
};

export default Home;
