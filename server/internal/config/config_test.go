package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLoadDefaults(t *testing.T) {
	t.Setenv("PORT", "")
	t.Setenv("DATABASE_URL", "")
	t.Setenv("PASSWORD_PEPPER", "")
	t.Setenv("COOKIE_SECURE", "")
	t.Setenv("CORS_ALLOWED_ORIGIN", "")

	cfg := Load()

	require.Equal(t, "8080", cfg.Port)
	require.Equal(t, "", cfg.DatabaseURL)
	require.Equal(t, "", cfg.PasswordPepper)
	require.True(t, cfg.CookieSecure, "CookieSecure should default to true")
	require.Equal(t, "http://localhost:3000", cfg.CORSAllowedOrigin)
}

func TestLoadOverrides(t *testing.T) {
	t.Setenv("PORT", "9090")
	t.Setenv("DATABASE_URL", "postgres://example")
	t.Setenv("PASSWORD_PEPPER", "super-secret")
	t.Setenv("COOKIE_SECURE", "false")
	t.Setenv("CORS_ALLOWED_ORIGIN", "https://wiki.example.com")

	cfg := Load()

	require.Equal(t, "9090", cfg.Port)
	require.Equal(t, "postgres://example", cfg.DatabaseURL)
	require.Equal(t, "super-secret", cfg.PasswordPepper)
	require.False(t, cfg.CookieSecure)
	require.Equal(t, "https://wiki.example.com", cfg.CORSAllowedOrigin)
}

func TestLoadCookieSecureOnlyFalseOnExplicitFalse(t *testing.T) {
	t.Setenv("COOKIE_SECURE", "anything-else")

	require.True(t, Load().CookieSecure, `only the literal string "false" should disable CookieSecure`)
}

func TestLoadReadsDotEnvFromCurrentDir(t *testing.T) {
	dir := t.TempDir()
	writeEnvFile(t, filepath.Join(dir, ".env"), "PORT=9999\n")
	chdir(t, dir)
	unsetenv(t, "PORT")

	require.Equal(t, "9999", Load().Port)
}

func TestLoadReadsDotEnvFromParentDir(t *testing.T) {
	// Mirrors running `cd server && go run ./cmd/server` with .env at the
	// repo root — the bug this test guards against: the server silently
	// ignored the repo-root .env entirely.
	root := t.TempDir()
	writeEnvFile(t, filepath.Join(root, ".env"), "PORT=8888\n")

	serverDir := filepath.Join(root, "server")
	require.NoError(t, os.Mkdir(serverDir, 0o755))
	chdir(t, serverDir)
	unsetenv(t, "PORT")

	require.Equal(t, "8888", Load().Port)
}

func TestLoadDoesNotOverrideRealEnvWithDotEnv(t *testing.T) {
	dir := t.TempDir()
	writeEnvFile(t, filepath.Join(dir, ".env"), "PORT=7777\n")
	chdir(t, dir)

	t.Setenv("PORT", "6543")

	require.Equal(t, "6543", Load().Port, "a real environment variable must win over a .env file value")
}

// unsetenv removes key from the environment for the duration of the test.
// Unlike t.Setenv(key, ""), which leaves the variable present-but-empty,
// this simulates a fresh shell where the variable was never set at all —
// the distinction matters because godotenv.Load only fills in variables
// that are entirely absent (checked via LookupEnv), not ones merely set to
// an empty string.
func unsetenv(t *testing.T, key string) {
	t.Helper()
	orig, wasSet := os.LookupEnv(key)
	require.NoError(t, os.Unsetenv(key))
	t.Cleanup(func() {
		if wasSet {
			require.NoError(t, os.Setenv(key, orig))
		}
	})
}

func chdir(t *testing.T, dir string) {
	t.Helper()
	orig, err := os.Getwd()
	require.NoError(t, err)
	require.NoError(t, os.Chdir(dir))
	t.Cleanup(func() {
		require.NoError(t, os.Chdir(orig))
	})
}

func writeEnvFile(t *testing.T, path, contents string) {
	t.Helper()
	require.NoError(t, os.WriteFile(path, []byte(contents), 0o644))
}
