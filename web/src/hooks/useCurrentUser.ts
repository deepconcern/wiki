"use client";

import { useQuery } from "@apollo/client/react";
import { graphql } from "@/gql";

export const GET_CURRENT_USER_QUERY = graphql(`
  query GetCurrentUser {
    user {
      me {
        id
        username
        kind
      }
    }
  }
`);

export function useCurrentUser() {
  // ssr: false — this identity check is owned by the client, not RSC (see
  // AGENTS.md). The SSR pass has no access to the browser's cookies, so
  // running it there would just report "logged out" every time.
  const { data, loading } = useQuery(GET_CURRENT_USER_QUERY, { ssr: false });

  return {
    user: data?.user.me ?? null,
    loading,
  };
}
