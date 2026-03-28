package jobs

import (
	"context"
	"log"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"github.com/baiest/discipline/internal/domain"
	"github.com/baiest/discipline/internal/messages"
	"github.com/baiest/discipline/internal/notifier"
	"github.com/baiest/discipline/internal/services"
	"github.com/baiest/discipline/internal/telegram"
)

// HydrationReminderJob runs every minute. It finds users whose next_remind_at
// has passed and sends a "drink water" notification with inline buttons.
// It also resets the daily count for users whose day has rolled over.
// sleepStartHour and sleepEndHour define the quiet window (e.g., 22 and 7);
// no reminders are sent during that window and next_remind_at is always
// advanced past it when the interval would land inside it.
func HydrationReminderJob(
	sender telegram.Sender,
	users services.UserService,
	hydration services.HydrationService,
	loc *time.Location,
	sleepStartHour, sleepEndHour int,
	notif notifier.Notifier,
) func(ctx context.Context) {
	if loc == nil {
		loc = time.UTC
	}
	return func(ctx context.Context) {
		// Never send reminders during the sleep window.
		if inSleepWindow(time.Now(), loc, sleepStartHour, sleepEndHour) {
			return
		}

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
			// Always skip past the sleep window so the next reminder lands in waking hours.
			interval := hydrationInterval(h.DailyGoal)
			next := skipSleepHours(time.Now().UTC().Add(interval), loc, sleepStartHour, sleepEndHour)
			if err := hydration.SetNextRemindAt(ctx, h.UserID, next); err != nil {
				log.Printf("hydration reminder job: set next remind user %d: %v", h.UserID, err)
				continue
			}

			msg := telegram.NewTTSMessage(user.TelegramID, messages.HydrationReminder(h.CurrentCount+1, h.DailyGoal))
			msg.ParseMode = tgbotapi.ModeMarkdown
			msg.ReplyMarkup = tgbotapi.NewInlineKeyboardMarkup(
				tgbotapi.NewInlineKeyboardRow(
					tgbotapi.NewInlineKeyboardButtonData(messages.BtnWaterDrank(), "water_drank:"),
					tgbotapi.NewInlineKeyboardButtonData(messages.BtnWaterSnooze(), "water_snooze:"),
				),
			)
			if err := sender.Send(ctx, msg); err != nil {
				log.Printf("hydration reminder job: send user %d: %v", user.ID, err)
			}

			if notif != nil {
				_ = notif.Notify(ctx, h.UserID, domain.EventHydrationReminder, map[string]any{
					"current_count": h.CurrentCount + 1,
					"daily_goal":    h.DailyGoal,
				})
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
