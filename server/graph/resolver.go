package graph

// This file will not be regenerated automatically.
//
// It serves as dependency injection for your app, add any dependencies you require
// here.

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/wyattbarnes/wiki/server/internal/auth"
	"github.com/wyattbarnes/wiki/server/internal/db/sqlcgen"
	"github.com/wyattbarnes/wiki/server/internal/httpctx"
)

type Resolver struct {
	DB   *sqlcgen.Queries
	Pool *pgxpool.Pool

	Passwords    *auth.PasswordHasher
	CookieSecure bool
}

// startSession creates a session row for userID and sets the session cookie
// on the response. Shared by signUp and login.
func (r *Resolver) startSession(ctx context.Context, userID pgtype.UUID) error {
	token, err := auth.NewSessionToken()
	if err != nil {
		return fmt.Errorf("generate session token: %w", err)
	}

	expiresAt := time.Now().Add(auth.SessionDuration)
	if err := r.DB.CreateSession(ctx, sqlcgen.CreateSessionParams{
		UserID:    userID,
		TokenHash: auth.HashSessionToken(token),
		ExpiresAt: pgtype.Timestamptz{Time: expiresAt, Valid: true},
	}); err != nil {
		return fmt.Errorf("create session: %w", err)
	}

	auth.SetSessionCookie(httpctx.ResponseWriter(ctx), token, expiresAt, r.CookieSecure)
	return nil
}
