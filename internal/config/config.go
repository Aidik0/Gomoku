// Package config reads the server's settings from environment variables once at
// startup. Using env vars (rather than flags or a config file) is the
// conventional "12-factor" approach for containerized apps: the same binary
// runs on your laptop and in Docker, and only the environment differs.
package config

import "os"

// Config holds every tunable setting. Keeping them in one struct means the rest
// of the program receives a single value instead of reading os.Getenv all over.
type Config struct {
	// Addr is the TCP address the HTTP server listens on, e.g. ":8080".
	Addr string

	// DBPath is where the SQLite file lives. Unused until the persistence
	// phase, but declared now so the config shape is stable.
	DBPath string
}

// Load reads the environment and fills in defaults for anything unset. Defaults
// are chosen so the program runs with zero configuration during local
// development.
func Load() Config {
	return Config{
		Addr:   ":" + getenv("PORT", "8080"),
		DBPath: getenv("DB_PATH", "data/gomoku.db"),
	}
}

// getenv returns the environment variable named key, or def if it is unset or
// empty.
func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
