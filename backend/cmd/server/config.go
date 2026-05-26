package main

import (
	"errors"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	Env         string
	Port        string
	DatabaseURL string
	JWTSecret   string
	MediaDir    string
}

func loadConfig() (Config, error) {
	_ = godotenv.Load(".env", "../.env")

	cfg := Config{
		Env:         envOrDefault("ENV", "DEV"),
		Port:        envOrDefault("PORT", "8080"),
		DatabaseURL: envOrDefault("DATABASE_URL", "postgres://opalchat:opalchat@localhost:5432/opalchat?sslmode=disable"),
		JWTSecret:   os.Getenv("JWT_SECRET"),
		MediaDir:    envOrDefault("MEDIA_DIR", "uploads"),
	}

	if cfg.JWTSecret == "" {
		if cfg.IsProd() {
			return Config{}, errors.New("JWT_SECRET is required in PROD")
		}
		cfg.JWTSecret = "dev-only-change-me"
	}

	return cfg, nil
}

func envOrDefault(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}

func (c Config) IsProd() bool {
	return strings.EqualFold(c.Env, "PROD")
}
