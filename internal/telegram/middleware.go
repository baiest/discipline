package telegram

import (
	"context"
	"fmt"
	"log"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

// Middleware wraps a Handler to add cross-cutting behaviour.
type Middleware func(next Handler) Handler

// LoggingMiddleware logs each update. Message text is intentionally NOT logged
// (M2 fix: messages may contain sensitive personal data such as habits,
// medication names, or health notes).
// Also flags slow operations (> 1s) which may indicate database issues or hangs.
func LoggingMiddleware() Middleware {
	return func(next Handler) Handler {
		return func(ctx context.Context, update tgbotapi.Update) error {
			start := time.Now()

			var who, what string
			switch {
			case update.Message != nil && update.Message.From != nil:
				who = update.Message.From.UserName
				// Log the command name only, never the full message body.
				if update.Message.IsCommand() {
					what = "/" + update.Message.Command()
				} else {
					what = "<message>"
				}
			case update.CallbackQuery != nil:
				who = update.CallbackQuery.From.UserName
				// Callback data can contain IDs but not free-form user text — safe to log.
				what = "callback:" + update.CallbackQuery.Data
			}

			err := next(ctx, update)
			elapsed := time.Since(start)

			// Flag slow handlers (may indicate N+1 queries, deadlocks, or other issues)
			if elapsed > 1*time.Second {
				log.Printf("⚠️  SLOW HANDLER [%s] from @%s took %v err=%v",
					what, who, elapsed, err)
			} else {
				log.Printf("telegram: id=%d from=@%s what=%s took=%s err=%v",
					update.UpdateID, who, what, elapsed, err)
			}
			return err
		}
	}
}

// AuthMiddleware rejects updates from users not in the allowlist.
// If allowedIDs is empty the bot is open to all users (log a warning at startup).
// H1 fix: prevents strangers from interacting with a personal bot.
func AuthMiddleware(allowedIDs []int64) Middleware {
	allowed := make(map[int64]struct{}, len(allowedIDs))
	for _, id := range allowedIDs {
		allowed[id] = struct{}{}
	}

	return func(next Handler) Handler {
		return func(ctx context.Context, update tgbotapi.Update) error {
			if len(allowed) == 0 {
				// No allowlist configured — open access. Already warned at startup.
				return next(ctx, update)
			}

			var userID int64
			switch {
			case update.Message != nil && update.Message.From != nil:
				userID = update.Message.From.ID
			case update.CallbackQuery != nil:
				userID = update.CallbackQuery.From.ID
			default:
				return nil // ignore update types we don't handle
			}

			if _, ok := allowed[userID]; !ok {
				log.Printf("auth: rejected update from unauthorized user %d", userID)
				return nil // silently ignore; do not reveal bot existence
			}
			return next(ctx, update)
		}
	}
}

// RecoveryMiddleware catches panics and converts them to log entries so the
// bot stays alive after unexpected runtime errors.
func RecoveryMiddleware() Middleware {
	return func(next Handler) Handler {
		return func(ctx context.Context, update tgbotapi.Update) (err error) {
			defer func() {
				if r := recover(); r != nil {
					log.Printf("❌ PANIC in update handler (id=%d): %v", update.UpdateID, r)
					// Don't swallow the error — let caller see something went wrong
					err = fmt.Errorf("handler panic: %v", r)
				}
			}()
			return next(ctx, update)
		}
	}
}
