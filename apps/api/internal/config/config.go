// Package config loads MeshInspect API settings from the environment.
//
// Every setting has a safe local default so `go run ./cmd/server` works
// without a .env file; production deployments set the environment
// explicitly (see docker-compose.yml).
package config

import (
	"os"
	"strconv"
)

// Config holds all runtime settings for the API server.
type Config struct {
	// Addr is the address the HTTP server listens on, e.g. ":8080".
	Addr string

	// DatabaseURL is the postgres connection string used by the API and
	// applied to by migrations.
	DatabaseURL string

	// DataDir is the root for stored mesh files and generated reports.
	DataDir string

	// MaxUploadBytes is the largest accepted mesh upload.
	MaxUploadBytes int64

	// MaxTriangles is the triangle count the analysis engine accepts
	// before it refuses a mesh as too complex.
	MaxTriangles int

	// JWTSecret signs session tokens. A dev default is allowed so local
	// runs work, but main.go warns loudly when it is used.
	JWTSecret string

	// MigrationsDir holds the goose SQL migrations applied at startup.
	MigrationsDir string
}

// Load reads the configuration from environment variables.
func Load() Config {
	return Config{
		Addr:           envOr("MI_ADDR", ":8080"),
		DatabaseURL:    envOr("MI_DATABASE_URL", "postgres://meshinspect:meshinspect@localhost:54330/meshinspect?sslmode=disable"),
		DataDir:        envOr("MI_DATA_DIR", "./data"),
		MaxUploadBytes: envInt64Or("MI_MAX_UPLOAD_BYTES", 100*1024*1024),
		MaxTriangles:   envIntOr("MI_MAX_TRIANGLES", 5_000_000),
		JWTSecret:      envOr("MI_JWT_SECRET", devJWTSecret),
		MigrationsDir:  envOr("MI_MIGRATIONS_DIR", "../../migrations"),
	}
}

// devJWTSecret only exists so `go run` works out of the box; main.go warns
// when it is in use.
const devJWTSecret = "meshinspect-development-secret-change-me"

// IsDevJWTSecret reports whether the given secret is the built-in default.
func IsDevJWTSecret(secret string) bool { return secret == devJWTSecret }

func envOr(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}

func envIntOr(key string, fallback int) int {
	if v, ok := os.LookupEnv(key); ok {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}

func envInt64Or(key string, fallback int64) int64 {
	if v, ok := os.LookupEnv(key); ok {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil {
			return n
		}
	}
	return fallback
}
