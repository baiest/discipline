package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Config holds all application configuration loaded from the environment.
type Config struct {
	TelegramToken  string
	DatabaseURL    string
	DatabaseDriver string // "sqlite" | "postgres"
	Debug          bool
	Timezone       string
	// AllowedUserIDs is the set of Telegram user IDs permitted to use the bot.
	// An empty slice means the bot is open to everyone (not recommended in production).
	// Set via ALLOWED_USER_IDS="123456,789012"
	AllowedUserIDs []int64
}

// Load reads configuration from environment variables and validates required fields.
func Load() (*Config, error) {
	token := os.Getenv("TELEGRAM_TOKEN")
	if token == "" {
		return nil, fmt.Errorf("TELEGRAM_TOKEN environment variable is required")
	}

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "discipline.db"
	}

	driver := os.Getenv("DATABASE_DRIVER")
	if driver == "" {
		driver = "sqlite"
	}

	debug, _ := strconv.ParseBool(os.Getenv("DEBUG"))

	tz := os.Getenv("TIMEZONE")
	if tz == "" {
		tz = "UTC"
	}

	var allowedIDs []int64
	if raw := os.Getenv("ALLOWED_USER_IDS"); raw != "" {
		for _, part := range strings.Split(raw, ",") {
			part = strings.TrimSpace(part)
			if part == "" {
				continue
			}
			id, err := strconv.ParseInt(part, 10, 64)
			if err != nil {
				return nil, fmt.Errorf("invalid ALLOWED_USER_IDS entry %q: %w", part, err)
			}
			allowedIDs = append(allowedIDs, id)
		}
	}

	return &Config{
		TelegramToken:  token,
		DatabaseURL:    dbURL,
		DatabaseDriver: driver,
		Debug:          debug,
		Timezone:       tz,
		AllowedUserIDs: allowedIDs,
	}, nil
}
