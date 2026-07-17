package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port              string
	DatabaseURL       string
	PasswordPepper    string
	CookieSecure      bool
	CORSAllowedOrigin string
}

func Load() Config {
	loadDotEnv()

	return Config{
		Port:              getenv("PORT", "8080"),
		DatabaseURL:       os.Getenv("DATABASE_URL"),
		PasswordPepper:    os.Getenv("PASSWORD_PEPPER"),
		CookieSecure:      getenv("COOKIE_SECURE", "true") != "false",
		CORSAllowedOrigin: getenv("CORS_ALLOWED_ORIGIN", "http://localhost:3000"),
	}
}

// loadDotEnv loads the repo-root .env file into the process environment, if
// present. It's optional — variables already set in the real environment
// always win (godotenv.Load never overrides them), and in production
// there's typically no .env file at all: the deployment platform injects
// real environment variables directly.
//
// The repo keeps a single .env at its root rather than one per app, so this
// checks both "./.env" (running from the repo root) and "../.env" (running
// from server/, e.g. `cd server && go run ./cmd/server`, per the README).
func loadDotEnv() {
	for _, path := range []string{".env", "../.env"} {
		if _, err := os.Stat(path); err != nil {
			continue
		}
		if err := godotenv.Load(path); err != nil {
			log.Printf("warning: failed to load %s: %v", path, err)
		}
		return
	}
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
