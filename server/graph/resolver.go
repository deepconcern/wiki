package graph

// This file will not be regenerated automatically.
//
// It serves as dependency injection for your app, add any dependencies you require
// here.

import "github.com/wyattbarnes/wiki/server/internal/db/sqlcgen"

type Resolver struct {
	DB *sqlcgen.Queries
}
