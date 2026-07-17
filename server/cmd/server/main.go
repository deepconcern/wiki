package main

import (
	"context"
	"log"
	"net/http"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/extension"
	"github.com/99designs/gqlgen/graphql/handler/lru"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/vektah/gqlparser/v2/ast"
	"github.com/wyattbarnes/wiki/server/graph"
	"github.com/wyattbarnes/wiki/server/internal/auth"
	"github.com/wyattbarnes/wiki/server/internal/config"
	"github.com/wyattbarnes/wiki/server/internal/cors"
	"github.com/wyattbarnes/wiki/server/internal/db/sqlcgen"
	"github.com/wyattbarnes/wiki/server/internal/httpctx"
	"github.com/wyattbarnes/wiki/server/internal/migrate"
)

func main() {
	cfg := config.Load()

	if cfg.PasswordPepper == "" {
		log.Fatal("PASSWORD_PEPPER environment variable must be set")
	}

	log.Print("applying database migrations...")
	if err := migrate.Up(cfg.DatabaseURL); err != nil {
		log.Fatalf("failed to apply database migrations: %v", err)
	}
	log.Print("database migrations up to date")

	pool, err := pgxpool.New(context.Background(), cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("failed to create database pool: %v", err)
	}
	defer pool.Close()

	srv := handler.New(graph.NewExecutableSchema(graph.Config{
		Resolvers: &graph.Resolver{
			DB:           sqlcgen.New(pool),
			Pool:         pool,
			Passwords:    auth.NewPasswordHasher(cfg.PasswordPepper),
			CookieSecure: cfg.CookieSecure,
		},
	}))

	srv.AddTransport(transport.Options{})
	srv.AddTransport(transport.GET{})
	srv.AddTransport(transport.POST{})

	srv.SetQueryCache(lru.New[*ast.QueryDocument](1000))

	srv.Use(extension.Introspection{})
	srv.Use(extension.AutomaticPersistedQuery{
		Cache: lru.New[string](100),
	})

	http.Handle("/", playground.Handler("GraphQL playground", "/query"))
	http.Handle("/query", cors.Middleware(cfg.CORSAllowedOrigin)(httpctx.Middleware(srv)))

	log.Printf("connect to http://localhost:%s/ for GraphQL playground", cfg.Port)
	log.Fatal(http.ListenAndServe(":"+cfg.Port, nil))
}
