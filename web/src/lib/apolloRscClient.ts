import { HttpLink } from "@apollo/client";
import {
  registerApolloClient,
  ApolloClient,
  InMemoryCache,
} from "@apollo/client-integration-nextjs";

// For querying directly in React Server Components. Keep queries made here
// separate from queries made via ApolloWrapper's client-side hooks — RSC
// results don't reactively update in the browser, so overlapping the two
// leads to stale/inconsistent UI. See:
// https://github.com/apollographql/apollo-client-integrations
export const { getClient, query, PreloadQuery } = registerApolloClient(() => {
  return new ApolloClient({
    cache: new InMemoryCache(),
    link: new HttpLink({
      // Must be absolute — relative URLs cannot be used during SSR.
      uri: process.env.NEXT_PUBLIC_GRAPHQL_URL,
    }),
  });
});
