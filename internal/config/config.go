package config

import (
	"os"
	"strconv"
)

type Config struct {
	DatabaseURL       string
	Port              string
	Workers           int
	RequestTimeoutMs  int
	MaxBodyBytes      int64
	APIKey            string
	JWTSecret         string
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" { return v }
	return def
}

func atoi(s string, def int) int {
	if n, err := strconv.Atoi(s); err == nil { return n }
	return def
}

func atoi64(s string, def int64) int64 {
	if n, err := strconv.ParseInt(s, 10, 64); err == nil { return n }
	return def
}

func Load() Config {
	return Config{
		DatabaseURL:      getenv("DATABASE_URL", "postgres://eafya:68965@127.0.0.1:5432/rds?sslmode=disable"),
		Port:             getenv("PORT", "8082"),
		Workers:          atoi(getenv("WORKERS", "8"), 8),
		RequestTimeoutMs: atoi(getenv("REQUEST_TIMEOUT_MS", "8002"), 8000),
		MaxBodyBytes:     atoi64(getenv("MAX_BODY_BYTES", "1048576"), 1<<20),
		APIKey:           os.Getenv("API_KEY"),
		JWTSecret:        os.Getenv("JWT_SECRET"),
	}
}
