// Package config reads the backend's settings from environment variables.
package config

import "os"

// Config holds the backend's settings.
type Config struct {
	Addr   string // HTTP listen address, from PORT (default 8080)
	DBPath string // SQLite database file, from DB_PATH (default sample.db)
}

// Load reads the settings from the environment, with defaults for local
// development.
func Load() Config {
	return Config{
		Addr:   ":" + getenv("PORT", "8080"),
		DBPath: getenv("DB_PATH", "sample.db"),
	}
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
