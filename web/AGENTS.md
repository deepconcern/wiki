<!-- BEGIN:nextjs-agent-rules -->
# This is NOT the Next.js you know

This version has breaking changes — APIs, conventions, and file structure may all differ from your training data. Read the relevant guide in `node_modules/next/dist/docs/` before writing any code. Heed deprecation notices.
<!-- END:nextjs-agent-rules -->

## Project structure

Alongside `src/app/` (which holds only Next.js routing conventions — pages,
layouts, route handlers, etc.), keep these top-level directories under `src/`:

- `components/` — shared React components
- `hooks/` — shared hooks, including hooks that belong to a given context
  (e.g. `useAuth.ts` lives here even though `AuthContext` lives in `context/`)
- `context/` — React context objects and their providers only; a context's
  companion hook belongs in `hooks/`, not here
- `lib/` — everything else (utilities, types, API clients, constants, etc.)
- `gql/` — generated GraphQL codegen output only; see the GraphQL section
  below. Do not put hand-written code here.

## File naming

If a file has a single export, name the file after that export
(e.g. a file exporting `myFunc` is `myFunc.ts`; a component `PageHeader` is
`PageHeader.tsx`).

Exception: Next.js special files (`page.tsx`, `layout.tsx`, `loading.tsx`,
`error.tsx`, `not-found.tsx`, `route.ts`, etc.) keep their required Next.js
names regardless of what they export.

## Exports

Do not write default exports. Named exports only, even for a file's sole
export — this keeps imports consistent and renames/refactors safe.

Exception: files that are required by a framework/tool to use a default
export are exempt — most notably Next.js special files under `app/`
(`page.tsx`, `layout.tsx`, etc. must default-export their component). If a
third-party library only offers a default export, re-export or consume it as
needed; don't add new default exports of your own on top of it.

## Styling

Use Tailwind utility classes directly on elements. If the same combination of
classes starts repeating across usages, extract a reusable component instead
of copy-pasting the class list (and instead of reaching for `@apply`).

## GraphQL

Operations are written with the typed `graphql()` tag from `@/gql` (via
[`@graphql-codegen/client-preset`](https://the-guild.dev/graphql/codegen)),
not with plain `gql` template strings or hand-written types:

```ts
import { graphql } from "@/gql";

const pagesQuery = graphql(`
  query Pages {
    page {
      all {
        id
        slug
        title
      }
    }
  }
`);
```

`codegen.ts` points `schema` at `../server/graph/schema.graphqls` directly
(no running backend required) and scans `documents: ["src/**/*.{ts,tsx}"]`
for `graphql(...)` calls. After adding or editing an operation, run:

```bash
bun run codegen
```

`src/gql/**` is generated output — checked in, but never hand-edited
(regenerate instead) and excluded from ESLint. The normal
file-naming/single-export rules above don't apply to it, same as other
generated code in this repo (see the root `AGENTS.md` for the backend
equivalent).

### Apollo Client

Data fetching uses [Apollo Client](https://www.apollographql.com/docs/react)
via [`@apollo/client-integration-nextjs`](https://github.com/apollographql/apollo-client-integrations),
which exists because the App Router needs two *separate* Apollo setups — do
not mix them:

- **Server Components** — `src/lib/apolloRscClient.ts` exports `getClient`
  and `query` (`registerApolloClient(...)`) for querying directly in RSCs.
- **Client Components** — `src/context/ApolloWrapper.tsx` wraps the app in
  `ApolloNextAppProvider` (built from the factory in `src/lib/makeClient.ts`)
  so hooks like `useSuspenseQuery` work in `"use client"` components, which
  Next.js also renders once during SSR. It's wired into the root layout
  (`src/app/layout.tsx`).

Per the integration's own docs: don't query the same data in both places.
RSC query results are static for that render and won't reactively update in
the browser when the client-side cache changes (e.g. after a mutation),
which produces UI inconsistencies if the two overlap. Decide per-query which
side owns it.

Both clients read `NEXT_PUBLIC_GRAPHQL_URL` (see `.env.example`), which must
be an absolute URL — Apollo's SSR/RSC handling cannot use a relative one.
