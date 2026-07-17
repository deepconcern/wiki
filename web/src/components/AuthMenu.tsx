"use client";

import type { FC } from "react";
import Link from "next/link";
import { useMutation } from "@apollo/client/react";
import { graphql } from "@/gql";
import { useCurrentUser } from "@/hooks/useCurrentUser";

export const LOGOUT_MUTATION = graphql(`
  mutation Logout {
    user {
      logout
    }
  }
`);

export const AuthMenu: FC = () => {
  const { user, loading } = useCurrentUser();
  const [logout, { loading: loggingOut }] = useMutation(LOGOUT_MUTATION, {
    refetchQueries: ["GetCurrentUser"],
    awaitRefetchQueries: true,
  });

  if (loading) {
    return null;
  }

  if (!user) {
    return (
      <Link
        href="/login"
        className="text-sm font-medium text-zinc-950 dark:text-zinc-50"
      >
        Log in
      </Link>
    );
  }

  return (
    <div className="flex items-center gap-3 text-sm">
      <span className="text-zinc-600 dark:text-zinc-400">
        {user.username}
      </span>
      <button
        type="button"
        disabled={loggingOut}
        onClick={() => logout()}
        className="font-medium text-zinc-950 disabled:opacity-50 dark:text-zinc-50"
      >
        Log out
      </button>
    </div>
  );
};
