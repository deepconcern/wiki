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

## Components

Write components as anonymous function expressions typed with `FC`, assigned
to a `const`, not `function` declarations:

```tsx
import type { FC } from "react";

type PageHeaderProps = {
  title: string;
};

export const PageHeader: FC<PageHeaderProps> = ({ title }) => {
  return <h1>{title}</h1>;
};
```

- Props get their own named type, `<ComponentName>Props` — don't inline the
  props type in the destructured parameter.
- If the only prop is `children`, use `PropsWithChildren` instead of
  redeclaring `children` yourself: `FC<PropsWithChildren>`, or
  `FC<PropsWithChildren<PageHeaderProps>>` if there are other props too.
- Export non-default at the declaration (`export const Foo: FC<...> = ...`).
  The default-export exception above still applies to Next.js special files —
  there, define the `const` as normal and default-export it separately
  (`export default RootLayout;`), since `export default const X = ...` isn't
  valid syntax.

More generally: prefer anonymous function expressions (arrow functions) over
`function` declarations/expressions everywhere — especially callbacks — with
two exceptions: top-level non-component functions (plain helpers, hooks) and
cases that genuinely need a `function` (hoisting, generators, dynamic `this`).

## Constants

Top-level constants — values that don't change during the life of the app,
declared at the top of a file (not inside a function body) — use
`SCREAMING_SNAKE_CASE`:

```ts
const MAX_TITLE_LENGTH = 120;
const DEFAULT_PAGE_SIZE = 20;
```

Components and function expressions don't count, even though they're also
`const` at the top of a file — normal naming rules apply to those
(`export const PageHeader: FC = () => ...` / `const formatDate = (d: Date) => ...`).

Exception: names a framework requires to be exact and lowercase, e.g. Next.js's
`export const metadata` in `layout.tsx`/`page.tsx`. Same idea as the
file-naming exception above — the framework looks for that literal name.

## Styling

Use Tailwind utility classes directly on elements. If the same combination of
classes starts repeating across usages, extract a reusable component instead
of copy-pasting the class list (and instead of reaching for `@apply`).

## GraphQL

Operations are written with the typed `graphql()` tag from `@/gql` (via
[`@graphql-codegen/client-preset`](https://the-guild.dev/graphql/codegen)),
not with plain `gql` template strings or hand-written types.

Name the constant holding the operation `<OPERATION_NAME>_QUERY` or
`<OPERATION_NAME>_MUTATION` in `SCREAMING_SNAKE_CASE` (per the Constants rule
above), and give the GraphQL operation itself the matching PascalCase name:

```ts
import { graphql } from "@/gql";

const LIST_PAGES_QUERY = graphql(`
  query ListPages {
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

If a component/hook's test needs to mock the operation (see Testing below),
export the constant instead of redeclaring the query/mutation text in the
test file — a second copy of the same operation text will silently drift
from the real one:

```ts
export const GET_CURRENT_USER_QUERY = graphql(`...`);
```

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

`makeClient.ts`'s `HttpLink` sets `credentials: "include"`. Don't drop this
in a refactor — the backend is a different origin (different port in dev,
likely a different subdomain in prod), and `fetch()`'s default
`credentials: "same-origin"` means the browser silently *both* refuses to
send the session cookie back *and* refuses to store it from `Set-Cookie` in
the first place. The response header still shows up in dev tools either
way, which is what makes this bug easy to misdiagnose as a backend problem —
if login/session cookies stop working, check this setting before anything
else. Neither `MockedProvider` (fully mocks the network layer) nor curl
(has no browser credentials policy to begin with) can catch this class of
bug — it needs a real browser.

## Testing

`bun test` (Bun's built-in runner — Jest-compatible API, no separate Vitest/
Jest toolchain needed) with
[React Testing Library](https://testing-library.com/). Test files are
colocated with the code they test, named `<name>.test.ts(x)`.

- `bunfig.toml` preloads `test/happydom.ts` (registers a DOM globally via
  `@happy-dom/global-registrator`) then `test/setup.ts` (registers
  `@testing-library/jest-dom` matchers into `bun:test`'s `expect`, and
  cleans up the DOM after each test). **Keep these as two separate preload
  files, in that order** — `@testing-library/react`'s own import gets
  hoisted above same-file code by ESM import hoisting, so if DOM
  registration and the testing-library import are in one file, the import
  evaluates before the DOM exists and testing-library breaks.
- `test/jest-dom.d.ts` declaration-merges jest-dom's matcher types onto
  `bun:test`'s `Matchers` interface, so `toBeInTheDocument()` etc. typecheck.
  This is Bun's own documented recipe for jest-dom
  (`node_modules/bun-types/docs/guides/test/testing-library.mdx`) — don't
  improvise a different shape if it stops working after a dependency bump.
- Mock GraphQL with `MockedProvider` from `@apollo/client/testing/react`,
  matching `request.query` against the operation's exported constant (see
  the GraphQL section above). To simulate a resolver error, use
  `result: { errors: [new GraphQLError("message")] }` (from `graphql`), not
  the mock's `error` field — `error` simulates a network failure, not a
  GraphQL error response.
- Components using `next/navigation` (`useRouter`, etc.) need it mocked —
  there's no App Router context in a plain RTL render:
  ```ts
  mock.module("next/navigation", () => ({
    useRouter: () => ({ push: mock() }),
  }));
  ```
  This must run before importing the component under test, so `await
  import(...)` it after the `mock.module` call rather than using a static
  top-level `import`. `next/link` does *not* need this — it renders fine
  standalone.
- When two elements can show the same accessible name at once (e.g. a mode
  toggle and a submit button both saying "Sign up"), don't reach for a
  brittle DOM query to work around it — `getAllByRole` + filter (e.g. by
  `type` attribute) is the RTL-idiomatic way to disambiguate two real,
  distinct interactive elements.
