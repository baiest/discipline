package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"

	"github.com/baiest/discipline/internal/auth"
)

func main() {
	godotenv.Load()

	port := envOrDefault("AUTH_PORT", "8081")
	cfg := auth.Config{
		Port:          port,
		DatabaseURL:   envOrDefault("AUTH_DATABASE_URL", "auth.db"),
		JWTSecret:     requiredEnv("JWT_SECRET"),
		AccessExpiry:  parseDuration(envOrDefault("JWT_EXPIRY", "1h")),
		RefreshExpiry: parseDuration(envOrDefault("JWT_REFRESH_EXPIRY", "168h")),
		PublicURL:      envOrDefault("AUTH_PUBLIC_URL", "http://localhost:"+port),
		AppScheme:      envOrDefault("APP_SCHEME", "discipline"),
		BotDatabaseURL: os.Getenv("DATABASE_URL"), // empty = linker disabled
	}

	srv, err := auth.NewServer(cfg)
	if err != nil {
		log.Fatalf("[auth] failed to start: %v", err)
	}
	defer srv.Close()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := srv.Run(ctx); err != nil {
		log.Fatalf("[auth] server error: %v", err)
	}
}

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func requiredEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		log.Fatalf("[auth] required env var %s is not set", key)
	}
	return v
}

func parseDuration(s string) time.Duration {
	d, err := time.ParseDuration(s)
	if err != nil {
		log.Fatalf("[auth] invalid duration %q: %v", s, err)
	}
	return d
}
