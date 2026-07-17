# Wiki

A self-hostable wiki.

## Stack

- **Frontend** (`web/`): Next.js, React, TypeScript, Tailwind CSS, run with [Bun](https://bun.sh); [Apollo Client](https://www.apollographql.com/docs/react) for data fetching, with typed operations via [GraphQL Code Generator](https://the-guild.dev/graphql/codegen)
- **Backend** (`server/`): Go, [gqlgen](https://gqlgen.com) (GraphQL), [sqlc](https://sqlc.dev) (typed SQL), [golang-migrate](https://github.com/golang-migrate/migrate) (schema migrations, applied automatically on server startup)
- **Database**: PostgreSQL

## Project layout

```
.
├── web/     # Next.js frontend
├── server/  # Go GraphQL backend
└── docker-compose.yml  # local PostgreSQL for development
```

## Prerequisites

- [Bun](https://bun.sh)
- [Go](https://go.dev) 1.26+
- PostgreSQL (or Docker, to run the provided `docker-compose.yml`)

## Setup

1. Copy `.env.example` to `.env` and fill in `DATABASE_URL` with your PostgreSQL connection string.
   - To use the bundled dev database instead: `docker compose up -d`, then set
     `DATABASE_URL=postgres://wiki:wiki@localhost:5432/wiki?sslmode=disable`.
2. Fill in `PASSWORD_PEPPER` in `.env` — a secret used when hashing user
   passwords. Generate one with `openssl rand -base64 32`. The server refuses
   to start without it.

There's no separate migration step — the server applies any pending
migrations itself on startup (see below).

## Running the backend

```bash
cd server
go run ./cmd/server
```

The GraphQL playground is served at `http://localhost:8080/`. On startup the
server applies any pending files in `server/db/migrations/` to `DATABASE_URL`
before accepting connections — safe to run on every boot, including against
an already-up-to-date database (a no-op) or from multiple instances starting
at once (serialized via a Postgres advisory lock). To add a migration,
add a new `NNNN_description.up.sql` / `.down.sql` pair with the next number —
no CLI needed, the files are embedded into the binary directly.

After changing `server/graph/schema.graphqls`, regenerate resolver code:

```bash
go run github.com/99designs/gqlgen generate
```

After changing files in `server/db/queries/` or `server/db/migrations/`, regenerate
the typed DB layer:

```bash
go run github.com/sqlc-dev/sqlc/cmd/sqlc generate
```

## Running the frontend

```bash
cd web
cp .env.example .env.local  # NEXT_PUBLIC_GRAPHQL_URL, defaults to the backend above
bun install
bun run dev
```

The app is served at `http://localhost:3000/`.

After adding or editing a GraphQL operation (or changing the backend schema),
regenerate frontend types:

```bash
bun run codegen
```

## Authentication

Username/password auth, implemented as HttpOnly session cookies (not
tokens returned to the client). Passwords are hashed with Argon2id, salted
per-password and additionally peppered with `PASSWORD_PEPPER`. See
`server/internal/auth/` and the `UserQuery`/`UserMutation` GraphQL types.

If you change `NEXT_PUBLIC_GRAPHQL_URL` or run the frontend on a different
origin/port, update `CORS_ALLOWED_ORIGIN` on the backend to match — the
browser won't send the session cookie cross-origin otherwise.

## Testing

Backend:

```bash
cd server
go test ./...                  # unit tests only (fast, no DB)
TEST_DATABASE_URL="postgres://wiki:wiki@localhost:5432/wiki_test?sslmode=disable" go test ./... -count=1
```

Integration tests (`server/graph/integration_test.go`) exercise resolvers
against a real Postgres database and skip themselves individually if
`TEST_DATABASE_URL` isn't set. Point it at a scratch database — the suite
applies migrations automatically on a fresh one and truncates app tables at
the start of each run otherwise, so don't point it at real data.

Frontend:

```bash
cd web
bun test
```

## Contributing

See [AGENTS.md](./AGENTS.md) for conventions used throughout this repo.
