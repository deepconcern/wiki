import type { FC } from "react";
import Link from "next/link";
import { AuthMenu } from "@/components/AuthMenu";

export const SiteHeader: FC = () => {
  return (
    <header className="flex items-center justify-between border-b border-zinc-200 px-6 py-4 dark:border-zinc-800">
      <Link
        href="/"
        className="text-lg font-semibold text-zinc-950 dark:text-zinc-50"
      >
        Wiki
      </Link>
      <AuthMenu />
    </header>
  );
};
