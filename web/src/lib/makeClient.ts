import { HttpLink } from "@apollo/client";
import { ApolloClient, InMemoryCache } from "@apollo/client-integration-nextjs";

export function makeClient() {
  const httpLink = new HttpLink({
    // Must be absolute — relative URLs cannot be used during SSR.
    uri: process.env.NEXT_PUBLIC_GRAPHQL_URL,
    // The backend is on a different origin (different port) in dev, and
    // likely a different subdomain in prod. Without this, fetch()'s default
    // credentials: "same-origin" means the browser both won't send the
    // session cookie back AND won't store it from Set-Cookie in the first
    // place — the response header is still visible in dev tools either way,
    // which is what makes this particular bug easy to misdiagnose.
    credentials: "include",
  });

  return new ApolloClient({
    cache: new InMemoryCache(),
    link: httpLink,
  });
}
