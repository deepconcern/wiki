# AGENTS.md

Guidance for agents (and humans) working in this repo. See `README.md` for
stack details and run instructions.

## Repo structure

- `web/` — Next.js frontend (Bun, React, TypeScript, Tailwind). Has its own
  `AGENTS.md` with Next.js-version-specific notes and frontend coding
  guidelines (project structure, file naming, exports, styling).
- `server/` — Go backend (gqlgen + sqlc, PostgreSQL).

## GraphQL schema conventions (`server/graph/schema.graphqls`)

**Namespace queries and mutations per domain object instead of adding leaf
fields directly to the root `Query`/`Mutation` types.**

Each object gets its own `<Object>Query` / `<Object>Mutation` type, and the
root `Query`/`Mutation` just expose that namespace:

```graphql
type Query {
  page: PageQuery!
}

type Mutation {
  page: PageMutation!
}

type PageQuery {
  all: [Page!]! @goField(forceResolver: true)
  bySlug(slug: String!): Page @goField(forceResolver: true)
}

type PageMutation {
  create(input: NewPage!): Page! @goField(forceResolver: true)
}
```

Why: as the schema grows, a flat root `Query`/`Mutation` turns into an
unstructured pile of dozens of unrelated fields. Namespacing by object keeps
related operations grouped, keeps client queries readable
(`page { bySlug(slug: "x") { title } }`), and keeps resolver files organized
one-per-object.

Rules when adding a new domain object (e.g. `User`):

1. Add the object type itself (`User`).
2. Add `UserQuery` / `UserMutation` types with the actual operations.
3. Add a single field to the root `Query`/`Mutation` returning that namespace
   type (`user: UserQuery!`).
4. Mark every namespace leaf field `@goField(forceResolver: true)` — without
   it, gqlgen binds the field to a struct field on the (always-empty)
   namespace marker type instead of generating a real resolver, and it will
   silently return zero values.
5. Regenerate with `go run github.com/99designs/gqlgen generate` and
   implement the generated resolver methods in `server/graph/schema.resolvers.go`.

## Backend workflow

- Schema changes → edit `server/graph/schema.graphqls`, then run
  `go run github.com/99designs/gqlgen generate` from `server/`.
- SQL changes → edit `server/db/migrations/` (schema) and/or
  `server/db/queries/` (queries), then run
  `go run github.com/sqlc-dev/sqlc/cmd/sqlc generate` from `server/`.
- Both `gqlgen` and `sqlc` are declared as Go tool dependencies in `go.mod`
  (`go get -tool ...`), so no separate global install is required — `go run
  github.com/...` always resolves the pinned version.
- Generated files (`graph/generated.go`, `graph/model/models_gen.go`,
  `internal/db/sqlcgen/**`) are checked in but should not be hand-edited;
  re-run the generator instead.

## Environment

- `.env` at the repo root holds `DATABASE_URL` and `PORT` for the backend.
- `docker-compose.yml` at the repo root runs a local PostgreSQL instance for
  development.
