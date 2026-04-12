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
	// ReminderHour and ReminderMinute define when the daily reminder is sent.
	// Parsed from REMINDER_TIME="HH:MM". Default: 08:00.
	ReminderHour   int
	ReminderMinute int
	// MaxSchedulerJobs caps the number of jobs that can be registered.
	// The app refuses to start if the limit is exceeded. Default: 10.
	// Set via MAX_SCHEDULER_JOBS=20
	MaxSchedulerJobs int
	// NagAfterMinutes is how many minutes after the due-time reminder the bot
	// will nag the user if the task is still pending. Default: 15.
	// Set via NAG_AFTER_MINUTES=10
	NagAfterMinutes int
	// MaxNags is the maximum number of nag messages sent before the task is
	// marked overdue and nagging stops. Default: 3.
	// Set via MAX_NAGS=5
	MaxNags int
	// JWTSecret is the shared HMAC secret used to sign Telegram link tokens.
	// Must match the Auth Service's JWT_SECRET. If empty, /link is disabled.
	JWTSecret string
	// AuthPublicURL is the externally reachable base URL of the Auth Service.
	// Used by /login to build the button URL sent to the user.
	// e.g. "https://auth.yourdomain.com"  Default: "http://localhost:8081"
	AuthPublicURL string
	// LoginFlowMode controls how /login shows the link: "url" or "callback".
	// "url": Opens a button with the URL (production mode, requires public AuthPublicURL).
	// "callback": Shows the token in a message or sends via callback (development mode).
	// Default: "url"
	LoginFlowMode string
	// SleepStartHour and SleepEndHour define the quiet window where no
	// hydration reminders are sent. Parsed from SLEEP_START and SLEEP_END
	// (HH:MM format). The window wraps around midnight.
	// Defaults: SLEEP_START=22:00, SLEEP_END=07:00.
	SleepStartHour int
	SleepEndHour   int
	// UndoExpiresMinutes is how many minutes the undo button remains active
	// after a task is marked done. Default: 2.
	// Set via UNDO_EXPIRES_MINUTES=2
	UndoExpiresMinutes int
	// RecurringNagIntervalMinutes is the interval (in minutes) between nag
	// messages for recurring tasks (weekly, biweekly, monthly). Recurring tasks
	// are never marked overdue — they nag indefinitely until completed.
	// Default: 60. Set via RECURRING_NAG_INTERVAL_MINUTES=60
	RecurringNagIntervalMinutes int
	// Locale is the BCP-47 language tag used for all bot messages.
	// Supported values: "en", "es", "es-CO". Default: "es".
	// Set via LOCALE=es-CO
	Locale string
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

	reminderHour, reminderMinute := 8, 0
	if raw := os.Getenv("REMINDER_TIME"); raw != "" {
		parts := strings.SplitN(raw, ":", 2)
		if len(parts) != 2 {
			return nil, fmt.Errorf("REMINDER_TIME must be in HH:MM format, got %q", raw)
		}
		h, errH := strconv.Atoi(parts[0])
		m, errM := strconv.Atoi(parts[1])
		if errH != nil || errM != nil || h < 0 || h > 23 || m < 0 || m > 59 {
			return nil, fmt.Errorf("REMINDER_TIME %q is not a valid time (00:00–23:59)", raw)
		}
		reminderHour, reminderMinute = h, m
	}

	maxJobs := 12
	if raw := os.Getenv("MAX_SCHEDULER_JOBS"); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v < 1 {
			return nil, fmt.Errorf("MAX_SCHEDULER_JOBS must be a positive integer, got %q", raw)
		}
		maxJobs = v
	}

	nagAfterMinutes := 15
	if raw := os.Getenv("NAG_AFTER_MINUTES"); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v < 1 {
			return nil, fmt.Errorf("NAG_AFTER_MINUTES must be a positive integer, got %q", raw)
		}
		nagAfterMinutes = v
	}

	maxNags := 3
	if raw := os.Getenv("MAX_NAGS"); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v < 1 {
			return nil, fmt.Errorf("MAX_NAGS must be a positive integer, got %q", raw)
		}
		maxNags = v
	}

	jwtSecret := os.Getenv("JWT_SECRET")

	authPublicURL := os.Getenv("AUTH_PUBLIC_URL")
	if authPublicURL == "" {
		authPublicURL = "http://localhost:8081"
	}

	loginFlowMode := os.Getenv("LOGIN_FLOW_MODE")
	if loginFlowMode == "" {
		loginFlowMode = "url"
	}
	if loginFlowMode != "url" && loginFlowMode != "callback" {
		return nil, fmt.Errorf("LOGIN_FLOW_MODE must be 'url' or 'callback', got %q", loginFlowMode)
	}

	sleepStartHour, sleepEndHour := 22, 7
	if raw := os.Getenv("SLEEP_START"); raw != "" {
		parts := strings.SplitN(raw, ":", 2)
		if len(parts) != 2 {
			return nil, fmt.Errorf("SLEEP_START must be in HH:MM format, got %q", raw)
		}
		h, err := strconv.Atoi(parts[0])
		if err != nil || h < 0 || h > 23 {
			return nil, fmt.Errorf("SLEEP_START %q is not a valid time (00:00–23:59)", raw)
		}
		sleepStartHour = h
	}
	if raw := os.Getenv("SLEEP_END"); raw != "" {
		parts := strings.SplitN(raw, ":", 2)
		if len(parts) != 2 {
			return nil, fmt.Errorf("SLEEP_END must be in HH:MM format, got %q", raw)
		}
		h, err := strconv.Atoi(parts[0])
		if err != nil || h < 0 || h > 23 {
			return nil, fmt.Errorf("SLEEP_END %q is not a valid time (00:00–23:59)", raw)
		}
		sleepEndHour = h
	}

	undoExpiresMinutes := 2
	if raw := os.Getenv("UNDO_EXPIRES_MINUTES"); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v < 1 {
			return nil, fmt.Errorf("UNDO_EXPIRES_MINUTES must be a positive integer, got %q", raw)
		}
		undoExpiresMinutes = v
	}

	recurringNagIntervalMinutes := 60
	if raw := os.Getenv("RECURRING_NAG_INTERVAL_MINUTES"); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v < 1 {
			return nil, fmt.Errorf("RECURRING_NAG_INTERVAL_MINUTES must be a positive integer, got %q", raw)
		}
		recurringNagIntervalMinutes = v
	}

	locale := os.Getenv("LOCALE")
	if locale == "" {
		locale = "es"
	}
	validLocales := map[string]bool{"en": true, "es": true, "es-CO": true}
	if !validLocales[locale] {
		return nil, fmt.Errorf("LOCALE %q is not supported (valid: en, es, es-CO)", locale)
	}

	return &Config{
		TelegramToken:      token,
		DatabaseURL:        dbURL,
		DatabaseDriver:     driver,
		Debug:              debug,
		Timezone:           tz,
		AllowedUserIDs:     allowedIDs,
		ReminderHour:       reminderHour,
		ReminderMinute:     reminderMinute,
		MaxSchedulerJobs:   maxJobs,
		NagAfterMinutes:    nagAfterMinutes,
		MaxNags:            maxNags,
		JWTSecret:          jwtSecret,
		AuthPublicURL:      authPublicURL,
		LoginFlowMode:      loginFlowMode,
		SleepStartHour:     sleepStartHour,
		SleepEndHour:       sleepEndHour,
		UndoExpiresMinutes:          undoExpiresMinutes,
		RecurringNagIntervalMinutes: recurringNagIntervalMinutes,
		Locale:                      locale,
	}, nil
}
