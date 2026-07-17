# AGENTS.md

Guidance for agents (and humans) working in this repo. See `README.md` for
stack details and run instructions.

## Repo structure

- `web/` — Next.js frontend (Bun, React, TypeScript, Tailwind). Has its own
  `AGENTS.md` with Next.js-version-specific notes and frontend coding
  guidelines (project structure, file naming, exports, styling).
- `server/` — Go backend (gqlgen + sqlc, PostgreSQL).

## GraphQL schema conventions (`server/graph/*.graphqls`)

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

**One `.graphqls` file per domain.** `schema.graphqls` holds *only* the
`@goField` directive declaration and the root `Query`/`Mutation` types (a
table of contents mapping each domain to its namespace type, e.g.
`page: PageQuery!`) — everything else about a domain (its object type,
namespace types, inputs, enums) lives in its own `<domain>.graphqls` file
(`page.graphqls`, `user.graphqls`). `gqlgen.yml`'s `schema:` glob
(`graph/*.graphqls`) already picks up any file here, and cross-file type
references just work (SDL is merged before resolution) — there's no need for
`extend type`.

This is what keeps the generated resolver code split too:
`resolver.layout: follow-schema` in `gqlgen.yml` generates one
`<name>.resolvers.go` per *source* `.graphqls` file it found a field's home
type declared in — so `page.graphqls` gets `page.resolvers.go`,
`user.graphqls` gets `user.resolvers.go`, and `schema.graphqls` gets a small
`schema.resolvers.go` with just the root namespace hand-off resolvers
(`Query.page`, `Mutation.user`, etc. — the ones that just
`return &model.PageQuery{}, nil`). Follow the same split for hand-written
non-generated helpers that are naturally per-domain, e.g.
`page_convert.go`/`user_convert.go` rather than one `convert.go`.

If you ever rename or move a type between files and gqlgen's regeneration
leaves broken imports in the newly-created `<name>.resolvers.go` (it
preserves existing resolver *bodies* correctly across the move, but doesn't
infer each new file's required imports), that's expected — just fix the
import block by hand and rebuild.

Rules when adding a new domain object (e.g. `User`):

1. Create `<domain>.graphqls` with the object type itself (`User`).
2. In the same file, add `UserQuery` / `UserMutation` types with the actual
   operations.
3. In `schema.graphqls`, add a single field to the root `Query`/`Mutation`
   returning that namespace type (`user: UserQuery!`).
4. Mark every namespace leaf field `@goField(forceResolver: true)` — without
   it, gqlgen binds the field to a struct field on the (always-empty)
   namespace marker type instead of generating a real resolver, and it will
   silently return zero values.
5. Regenerate with `go run github.com/99designs/gqlgen generate` and
   implement the generated resolver methods in the new
   `server/graph/<domain>.resolvers.go`.

## Page content

`pages.content` is `jsonb` (migration `0003`), holding a
[TipTap](https://tiptap.dev)/ProseMirror JSON document — not free text.
GraphQL still carries it as `content: String!` (a JSON-encoded string) for
now; introducing a dedicated `JSON` scalar is a decision for whenever the
editor itself gets wired up on the frontend, not decided yet.

Validation currently implemented is deliberately shallow: `PageMutation.Create`
only checks `json.Valid` (is this JSON at all). It does **not** check that
the document matches TipTap's actual node/mark schema (e.g. a `bulletList`
containing only `listItem` children) — don't add that in Go by hand-copying
TipTap's content model; it'll drift every time a TipTap extension is added
or reconfigured on the frontend. If deeper structural validation is wanted,
prefer a small explicit node-type allowlist (catches garbage/malicious
payloads) over replicating full content-model semantics, and lean on
TipTap/ProseMirror's own schema validation (`Node.fromJSON`, free) on the
frontend for the real thing.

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

## Database migrations

Applied automatically by `cmd/server/main.go` on every startup via
`internal/migrate` (`golang-migrate`), before the server accepts any
connections — see the README for the user-facing explanation of why this is
safe (version-tracked, no-op when already current, lock-serialized against
concurrent instances).

- `server/db/migrations/migrations.go` embeds the `*.sql` files
  (`//go:embed`) into the compiled binary, so a deployed server doesn't need
  the `db/migrations` directory to exist alongside it — this is also why
  that file has to live inside `db/migrations/` itself rather than in
  `internal/migrate`: `//go:embed` can't reach outside (or sideways/up from)
  the directory of the `.go` file containing the directive.
- `internal/migrate.Up(databaseURL)` rewrites the `postgres://` scheme to
  `pgx5://` before handing it to golang-migrate — that's the scheme its
  `database/pgx/v5` driver registers itself under (it opens its own
  short-lived `database/sql` connection internally; it does not reuse the
  app's `pgxpool.Pool`). If you see a "unknown driver" error, this is almost
  always why.
- To add a migration, add the next `NNNN_description.up.sql` /
  `.down.sql` pair to `server/db/migrations/` — same as before, no new
  tooling to invoke. There's no CLI wired in, only the library (`Up` only);
  add `golang-migrate`'s CLI separately if you need `down`/`force`/`goto` for
  manual recovery from a dirty state.

## Authentication

Session-cookie based, implemented through the `user: UserQuery!` /
`user: UserMutation!` namespace (`signUp`, `login`, `logout`, `me`) — see the
GraphQL schema conventions above for why it's shaped that way.

- `server/internal/auth/` — Argon2id password hashing (peppered with
  `PASSWORD_PEPPER`) and opaque session tokens (only a hash is stored;
  `sessions` table). Not a general multi-provider abstraction — see the
  `password_credentials` table comment in
  `server/db/migrations/0002_auth.up.sql` for why credentials are split from
  `users` (room for other auth methods later without touching `users`).
- `server/internal/httpctx/` — gqlgen resolvers only get a `context.Context`;
  this middleware stashes the `http.ResponseWriter`/`*http.Request` in it so
  resolvers can read/set the session cookie.
- `server/internal/cors/` — required for the cookie to work at all: browsers
  won't send credentials cross-origin without `Access-Control-Allow-Origin`
  echoing the exact origin (not `*`) plus `Access-Control-Allow-Credentials`.
- `users.kind` (`human`/`ai`) exists for a planned second user type (AI
  agents as users) — not yet implemented, but added now so it isn't a
  migration on a live table later. Don't build out AI-user-specific logic
  until that's actually scoped.

## Testing (backend)

- Unit tests are colocated with the code they test (`*_test.go`), use the
  stdlib `testing` package plus `testify/require` for assertions, and never
  touch a database.
- Integration tests live in `server/graph/integration_test.go` (package
  `graph_test`, black-box against the package's exported API) and call
  resolver methods directly — bypassing the gqlgen HTTP/GraphQL transport,
  since that's thin generated code — against a real Postgres database.
  - Gated on `TEST_DATABASE_URL`; every test calls a `requireDB(t)` helper
    that does `t.Skip()` if it's unset, so `go test ./...` is safe to run
    with no database available (skips, doesn't fail).
  - `TestMain` calls the same `internal/migrate.Up` used by `cmd/server`
    (fresh database or already-migrated, either way — see Database
    migrations above), then truncates the app tables so each run starts
    from empty data regardless of what a previous run against the same
    database left behind.
  - Simulate an HTTP round trip with `httptest.NewRecorder()` /
    `httptest.NewRequest()` run through `httpctx.Middleware`, exactly like
    `cmd/server/main.go` does, so resolvers reading/writing cookies behave
    the same as in production. See `newTestRequest` in that file.
- When adding a new resolver, prefer extending the integration suite (it
  catches real DB/transaction/cookie bugs) over hand-rolled mocks of
  `sqlcgen.Queries` — the schema/query layer changes together often enough
  that a mock would constantly need updating to match.

## Environment

- `.env` at the repo root holds backend config: `DATABASE_URL`, `PORT`,
  `PASSWORD_PEPPER` (required), `COOKIE_SECURE`, `CORS_ALLOWED_ORIGIN`.
- `docker-compose.yml` at the repo root runs a local PostgreSQL instance for
  development.
- The Go backend doesn't get `.env` loading for free — nothing in the
  standard library does that. `internal/config.Load()` loads it explicitly
  via `github.com/joho/godotenv`, checking both `./.env` and `../.env` so it
  works whether you run from the repo root or from `server/` (the README's
  documented `cd server && go run ./cmd/server`). If you add a third place
  the server gets run from, add its relative path to that same check.
- `godotenv.Load` only fills in variables that are entirely *absent*
  (`os.LookupEnv` returns not-found) — a variable present-but-empty is
  treated as "already set" and is left alone. This tripped up the tests for
  this exact behavior (`t.Setenv(key, "")` doesn't simulate a real unset
  var); see `unsetenv` in `internal/config/config_test.go` if you need to
  test something similar.
