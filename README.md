# Wiki

A self-hostable wiki.

## Stack

- **Frontend** (`web/`): Next.js, React, TypeScript, Tailwind CSS, run with [Bun](https://bun.sh); [Apollo Client](https://www.apollographql.com/docs/react) for data fetching, with typed operations via [GraphQL Code Generator](https://the-guild.dev/graphql/codegen)
- **Backend** (`server/`): Go, [gqlgen](https://gqlgen.com) (GraphQL), [sqlc](https://sqlc.dev) (typed SQL)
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
2. Apply the database migrations in `server/db/migrations/` to your database
   (in order, `*.up.sql` files) using your migration tool of choice.

## Running the backend

```bash
cd server
go run ./cmd/server
```

The GraphQL playground is served at `http://localhost:8080/`.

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

## Contributing

See [AGENTS.md](./AGENTS.md) for conventions used throughout this repo.
