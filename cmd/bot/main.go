package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/joho/godotenv"

	"github.com/baiest/discipline/internal/app"
	"github.com/baiest/discipline/internal/config"
)

func main() {
	log.SetFlags(log.LstdFlags | log.Lshortfile)

	// Load .env if present. In production (Docker, systemd) env vars are
	// injected directly, so a missing file is not an error.
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file found, reading environment directly")
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	application, err := app.New(cfg)
	if err != nil {
		log.Fatalf("init: %v", err)
	}

	// Graceful shutdown on SIGINT / SIGTERM.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := application.Run(ctx); err != nil && err != context.Canceled {
		log.Fatalf("run: %v", err)
	}

	log.Println("shutdown complete")
}
