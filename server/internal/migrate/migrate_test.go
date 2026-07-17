package migrate

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestToPgx5URL(t *testing.T) {
	got, err := toPgx5URL("postgres://user:pass@localhost:5432/db?sslmode=disable")
	require.NoError(t, err)
	require.Equal(t, "pgx5://user:pass@localhost:5432/db?sslmode=disable", got)
}

func TestToPgx5URLInvalid(t *testing.T) {
	_, err := toPgx5URL("postgres://%zz")
	require.Error(t, err)
}

func TestUpAppliesMigrationsAndIsIdempotent(t *testing.T) {
	dbURL := os.Getenv("TEST_DATABASE_URL")
	if dbURL == "" {
		t.Skip("TEST_DATABASE_URL not set; skipping integration test")
	}

	require.NoError(t, Up(dbURL))
	// Already at the latest version — must be a no-op, not an error.
	require.NoError(t, Up(dbURL))
}
