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

const exercisePoints = 10

// ExerciseJob runs every minute and handles two phases:
//  1. Reminder phase: finds enabled habits whose time has come and sends a
//     "🏃 Exercise time" notification with ▶ Start and ⏰ Snooze buttons.
//  2. Completion phase: finds habits where the session timer has elapsed and
//     awards +10 points.
func ExerciseJob(
	sender telegram.Sender,
	users services.UserService,
	exercise services.ExerciseService,
	points services.PointsService,
	loc *time.Location,
) func(ctx context.Context) {
	if loc == nil {
		loc = time.UTC
	}
	return func(ctx context.Context) {
		now := time.Now()
		nowLocal := now.In(loc)
		today := nowLocal.Format("2006-01-02")
		nowHHMM := nowLocal.Format("15:04")

		habits, err := exercise.FindAllEnabled(ctx)
		if err != nil {
			log.Printf("exercise job: find enabled: %v", err)
			return
		}

		for _, h := range habits {
			// ── Completion phase ──────────────────────────────────────────────
			if h.ExerciseStartedAt != nil {
				deadline := h.ExerciseStartedAt.Add(time.Duration(h.DurationMinutes) * time.Minute)
				if !now.UTC().Before(deadline) {
					user, err := users.GetByID(ctx, h.UserID)
					if err != nil || user == nil {
						log.Printf("exercise job: get user %d: %v", h.UserID, err)
						continue
					}
					if err := exercise.CompleteSession(ctx, h.UserID); err != nil {
						log.Printf("exercise job: complete session user %d: %v", h.UserID, err)
						continue
					}
					if err := points.AwardPoints(ctx, h.UserID, exercisePoints, "Exercise session completed"); err != nil {
						log.Printf("exercise job: award points user %d: %v", h.UserID, err)
					}
					text := fmt.Sprintf(
						"🎉 *Workout completed\\!*\n\n%d minutes done\\. \\+%d points\\!",
						h.DurationMinutes, exercisePoints,
					)
					msg := tgbotapi.NewMessage(user.TelegramID, text)
					msg.ParseMode = tgbotapi.ModeMarkdownV2
					if err := sender.Send(ctx, msg); err != nil {
						log.Printf("exercise job: send completion user %d: %v", user.ID, err)
					}
				}
				// Don't send a reminder while a session is in progress.
				continue
			}

			// ── Reminder phase ────────────────────────────────────────────────
			// Skip if already completed today.
			if h.LastCompletedAt != nil && h.LastCompletedAt.In(loc).Format("2006-01-02") == today {
				continue
			}

			shouldRemind := false
			if h.NextRemindAt != nil {
				// Snooze override: fire when the snooze time has elapsed.
				if !now.UTC().Before(*h.NextRemindAt) {
					shouldRemind = true
				}
			} else {
				// Normal schedule: fire when current HH:MM matches exercise_time
				// and we haven't reminded today.
				remindedToday := h.LastRemindedAt != nil &&
					h.LastRemindedAt.In(loc).Format("2006-01-02") == today
				if nowHHMM == h.ExerciseTime && !remindedToday {
					shouldRemind = true
				}
			}

			if !shouldRemind {
				continue
			}

			user, err := users.GetByID(ctx, h.UserID)
			if err != nil || user == nil {
				log.Printf("exercise job: get user %d: %v", h.UserID, err)
				continue
			}

			// Stamp last_reminded_at BEFORE sending to prevent duplicate messages.
			if err := exercise.MarkReminded(ctx, h.UserID); err != nil {
				log.Printf("exercise job: mark reminded user %d: %v", h.UserID, err)
				continue
			}

			text := fmt.Sprintf("🏃 *Exercise time*\n\n%d minute workout", h.DurationMinutes)
			msg := tgbotapi.NewMessage(user.TelegramID, text)
			msg.ParseMode = tgbotapi.ModeMarkdown
			msg.ReplyMarkup = tgbotapi.NewInlineKeyboardMarkup(
				tgbotapi.NewInlineKeyboardRow(
					tgbotapi.NewInlineKeyboardButtonData("▶ Start", "exercise_start:"),
					tgbotapi.NewInlineKeyboardButtonData("⏰ Remind 5 minutes", "exercise_snooze:"),
				),
			)
			if err := sender.Send(ctx, msg); err != nil {
				log.Printf("exercise job: send user %d: %v", user.ID, err)
			}
		}
	}
}
