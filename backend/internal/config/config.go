package config

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

type Config struct {
	Addr, DBDriver, JWTSecret, StaticDir string
	DatabaseURL                          string
	CookieSecure                         bool
	SeedAdminPassword                    string
	SeedMechanicPassword                 string
}

// Load membaca file .env (bila ada); environment variable asli lebih diutamakan.
func Load(path string) (Config, error) {
	b, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return Config{}, err
	}
	for _, line := range strings.Split(string(b), "\n") {
		line = strings.TrimSpace(line)
		k, v, ok := strings.Cut(line, "=")
		if !ok || strings.HasPrefix(line, "#") {
			continue
		}
		if _, exists := os.LookupEnv(k); !exists {
			os.Setenv(k, strings.TrimSpace(v))
		}
	}
	c := Config{
		Addr:                 get("ADDR", "127.0.0.1:8080"),
		DBDriver:             get("DB_DRIVER", "memory"),
		DatabaseURL:          os.Getenv("DATABASE_URL"),
		JWTSecret:            os.Getenv("JWT_SECRET"),
		StaticDir:            get("STATIC_DIR", "../frontend/dist"),
		CookieSecure:         get("COOKIE_SECURE", "true") != "false",
		SeedAdminPassword:    os.Getenv("SEED_ADMIN_PASSWORD"),
		SeedMechanicPassword: os.Getenv("SEED_MEKANIK_PASSWORD"),
	}
	if c.DBDriver != "memory" && c.DBDriver != "postgres" {
		return c, fmt.Errorf("DB_DRIVER %q tidak dikenal, isi dengan postgres atau memory", c.DBDriver)
	}
	if c.DBDriver == "postgres" && c.DatabaseURL == "" {
		return c, errors.New("DATABASE_URL wajib diisi bila DB_DRIVER=postgres")
	}
	return c, nil
}

func get(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
