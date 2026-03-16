package jobs

import (
	"context"
	"fmt"
	"log"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"github.com/baiest/discipline/internal/services"
	"github.com/baiest/discipline/internal/telegram"
)

// HydrationReminderJob runs every minute. It finds users whose next_remind_at
// has passed and sends a "drink water" notification with inline buttons.
// It also resets the daily count for users whose day has rolled over.
func HydrationReminderJob(
	sender telegram.Sender,
	users services.UserService,
	hydration services.HydrationService,
	loc *time.Location,
) func(ctx context.Context) {
	if loc == nil {
		loc = time.UTC
	}
	return func(ctx context.Context) {
		due, err := hydration.FindDueReminders(ctx)
		if err != nil {
			log.Printf("hydration reminder job: find due: %v", err)
			return
		}

		for _, h := range due {
			// Lazy daily reset: if the stored date is stale, clear the count.
			today := time.Now().In(loc).Format("2006-01-02")
			if h.LastResetDate != today {
				if err := hydration.SetNextRemindAt(ctx, h.UserID, time.Now().UTC()); err != nil {
					log.Printf("hydration reminder job: reset user %d: %v", h.UserID, err)
				}
				// Re-fetch after reset; schedule next reminder from scratch.
				h.CurrentCount = 0
			}

			user, err := users.GetByID(ctx, h.UserID)
			if err != nil || user == nil {
				log.Printf("hydration reminder job: get user %d: %v", h.UserID, err)
				continue
			}

			// Set next_remind_at BEFORE sending so a crash doesn't duplicate the message.
			interval := hydrationInterval(h.DailyGoal)
			next := time.Now().UTC().Add(interval)
			if err := hydration.SetNextRemindAt(ctx, h.UserID, next); err != nil {
				log.Printf("hydration reminder job: set next remind user %d: %v", h.UserID, err)
				continue
			}

			text := fmt.Sprintf("💧 *Hydration reminder*\n\nGlass %d/%d",
				h.CurrentCount+1, h.DailyGoal)
			msg := tgbotapi.NewMessage(user.TelegramID, text)
			msg.ParseMode = tgbotapi.ModeMarkdown
			msg.ReplyMarkup = tgbotapi.NewInlineKeyboardMarkup(
				tgbotapi.NewInlineKeyboardRow(
					tgbotapi.NewInlineKeyboardButtonData("🥤 I drank it", "water_drank:"),
					tgbotapi.NewInlineKeyboardButtonData("⏰ Remind in 10 min", "water_snooze:"),
				),
			)
			if err := sender.Send(ctx, msg); err != nil {
				log.Printf("hydration reminder job: send user %d: %v", user.ID, err)
			}
		}
	}
}

// hydrationInterval computes the time between reminders given a daily goal,
// spread across 16 waking hours with a minimum of 30 minutes.
func hydrationInterval(goal int) time.Duration {
	if goal <= 0 {
		return 2 * time.Hour
	}
	mins := (16 * 60) / goal
	if mins < 30 {
		mins = 30
	}
	return time.Duration(mins) * time.Minute
}
