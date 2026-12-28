// PROVIDED: reads settings from environment variables (loaded from .env by the Makefile).
package config

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"time"
)

type Config struct {
	Addr              string
	DatabaseURL       string
	JWTPrivateKeyPath string
	JWTPublicKeyPath  string
	JWTTTL            time.Duration
	PolicyPath        string
	BackupDir         string
	SeedValue         int64
	SeedPassword      string
}

func Load() (*Config, error) {
	user, name := os.Getenv("DB_USER"), os.Getenv("DB_NAME")
	if user == "" || name == "" {
		return nil, fmt.Errorf("DB_USER and DB_NAME must be set (run `make setup`, then use the make targets)")
	}
	dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
		url.QueryEscape(user),
		url.QueryEscape(os.Getenv("DB_PASSWORD")),
		getenv("DB_HOST", "localhost"),
		getenv("DB_PORT", "5434"),
		name,
	)
	return &Config{
		Addr:              getenv("APP_ADDR", "127.0.0.1:8080"),
		DatabaseURL:       dsn,
		JWTPrivateKeyPath: getenv("JWT_PRIVATE_KEY", "keys/private.pem"),
		JWTPublicKeyPath:  getenv("JWT_PUBLIC_KEY", "keys/public.pem"),
		JWTTTL:            time.Duration(getenvInt("JWT_TTL_MINUTES", 30)) * time.Minute,
		PolicyPath:        getenv("POLICY_FILE", "policy.json"),
		BackupDir:         getenv("BACKUP_DIR", "backups"),
		SeedValue:         int64(getenvInt("SEED_VALUE", 42)),
		SeedPassword:      getenv("SEED_PASSWORD", "password123"),
	}, nil
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func getenvInt(key string, def int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}
