// Package config loads application settings from environment variables (via .env).
package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/Dev-Pradeep-NS/todo-api/internal/database"
	"github.com/Dev-Pradeep-NS/todo-api/internal/middleware"
	"github.com/joho/godotenv"
)

// Config holds runtime settings for the HTTP server, JWT, CORS, and database.
type Config struct {
	ServerPort string
	JWTSecret  string
	CORS       middleware.CORSConfig
	Database   database.DatabaseConfig
}

// Load reads .env from the working directory and builds a Config.
// SERVER_PORT (or PORT) and JWT_SECRET come from the environment; CORS lists are optional.
// Database connection fields are currently defaults in code—align them with your local Postgres.
func Load() (*Config, error) {
	if err := godotenv.Load(); err != nil {
		return nil, fmt.Errorf("error while loading env variables")
	}

	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = os.Getenv("PORT")
	}

	cors := middleware.DefaultCORSConfig()
	if v := os.Getenv("CORS_ALLOWED_ORIGINS"); v != "" {
		cors.AllowedOrigins = splitCSV(v)
	}
	if v := os.Getenv("CORS_ALLOWED_METHODS"); v != "" {
		cors.AllowedMethods = splitCSV(v)
	}
	if v := os.Getenv("CORS_ALLOWED_HEADERS"); v != "" {
		cors.AllowedHeaders = splitCSV(v)
	}

	cfg := &Config{
		ServerPort: port,
		JWTSecret:  os.Getenv("JWT_SECRET"),
		CORS:       cors,
		Database: database.DatabaseConfig{
			Host:     "localhost",
			Port:     5432,
			User:     "postgres",
			Password: "postgres",
			DBName:   "tododb",
		},
	}
	return cfg, nil
}

// splitCSV parses a comma-separated env value into a trimmed slice.
func splitCSV(s string) []string {
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if t := strings.TrimSpace(p); t != "" {
			out = append(out, t)
		}
	}
	return out
}
