package jobs

import (
	"context"
	"fmt"
	"log"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"github.com/baiest/discipline/internal/domain"
	"github.com/baiest/discipline/internal/messages"
	"github.com/baiest/discipline/internal/notifier"
	"github.com/baiest/discipline/internal/services"
	"github.com/baiest/discipline/internal/telegram"
)

const readingPoints = 10
const readingNagMinutes = 20

// ReadingJob runs every minute and handles two phases for every enabled session:
//  1. Reminder phase: sends a "📖 Reading time" notification with ▶ Start and
//     ❌ Not today buttons. A 20-min nag is scheduled after the first reminder
//     so ignored messages get a follow-up; "Not today" cancels the nag.
//  2. Completion phase: awards +10 points when the session timer elapses.
func ReadingJob(
	sender telegram.Sender,
	users services.UserService,
	reading services.ReadingService,
	points services.PointsService,
	loc *time.Location,
	notif notifier.Notifier,
) func(ctx context.Context) {
	if loc == nil {
		loc = time.UTC
	}
	return func(ctx context.Context) {
		now := time.Now()
		nowLocal := now.In(loc)
		today := nowLocal.Format("2006-01-02")

		sessions, err := reading.FindAllEnabled(ctx)
		if err != nil {
			log.Printf("reading job: find enabled: %v", err)
			return
		}

		for _, h := range sessions {
			// ── Completion phase ──────────────────────────────────────────────
			if h.ReadingStartedAt != nil {
				deadline := h.ReadingStartedAt.Add(time.Duration(h.DurationMinutes) * time.Minute)
				if !now.UTC().Before(deadline) {
					user, err := users.GetByID(ctx, h.UserID)
					if err != nil || user == nil {
						log.Printf("reading job: get user %d: %v", h.UserID, err)
						continue
					}
					if err := reading.CompleteSession(ctx, h.ID); err != nil {
						log.Printf("reading job: complete session %d: %v", h.ID, err)
						continue
					}
					if err := points.AwardPoints(ctx, h.UserID, readingPoints, "Reading session completed"); err != nil {
						log.Printf("reading job: award points user %d: %v", h.UserID, err)
					}
					msg := telegram.NewTTSMessage(user.TelegramID, messages.ReadingComplete(h.DurationMinutes, readingPoints))
					msg.ParseMode = tgbotapi.ModeMarkdownV2
					if err := sender.Send(ctx, msg); err != nil {
						log.Printf("reading job: send completion user %d: %v", user.ID, err)
					}

					if notif != nil {
						_ = notif.Notify(ctx, h.UserID, domain.EventReadingComplete, map[string]any{
							"duration_minutes": h.DurationMinutes,
							"points":           readingPoints,
						})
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

			// isFirstReminder distinguishes the scheduled daily reminder (first)
			// from the 20-min nag follow-up (second, via next_remind_at).
			isFirstReminder := h.LastRemindedAt == nil ||
				h.LastRemindedAt.In(loc).Format("2006-01-02") != today

			shouldRemind := false
			if h.NextRemindAt != nil {
				// Nag path: next_remind_at was set after the first reminder.
				if !now.UTC().Before(*h.NextRemindAt) {
					shouldRemind = true
				}
			} else if isFirstReminder {
				// Normal schedule: fire once the scheduled time has passed today.
				// Using >= instead of == recovers from missed minutes (restarts, etc.).
				scheduledToday, err := time.ParseInLocation("2006-01-02 15:04", today+" "+h.ReadingTime, loc)
				if err == nil && !nowLocal.Before(scheduledToday) {
					shouldRemind = true
				}
			}

			if !shouldRemind {
				continue
			}

			user, err := users.GetByID(ctx, h.UserID)
			if err != nil || user == nil {
				log.Printf("reading job: get user %d: %v", h.UserID, err)
				continue
			}

			msg := telegram.NewTTSMessage(user.TelegramID, messages.ReadingReminder(h.DurationMinutes))
			msg.ParseMode = tgbotapi.ModeMarkdown
			msg.ReplyMarkup = tgbotapi.NewInlineKeyboardMarkup(
				tgbotapi.NewInlineKeyboardRow(
					tgbotapi.NewInlineKeyboardButtonData(messages.BtnStartReading(), fmt.Sprintf("reading_start:%d", h.ID)),
					tgbotapi.NewInlineKeyboardButtonData(messages.BtnSilenceReading(), fmt.Sprintf("reading_skip:%d", h.ID)),
				),
			)
			if err := sender.Send(ctx, msg); err != nil {
				log.Printf("reading job: send user %d: %v", user.ID, err)
			}

			// After sending, update reminder state:
			if isFirstReminder {
				// First daily reminder: mark reminded and schedule 20-min nag.
				if err := reading.MarkReminded(ctx, h.ID); err != nil {
					log.Printf("reading job: mark reminded session %d: %v", h.ID, err)
				}
				nagDeadline := now.UTC().Add(time.Duration(readingNagMinutes) * time.Minute)
				_ = reading.SetNextRemindAt(ctx, h.ID, nagDeadline)
			} else {
				// Nag reminder (20-min follow-up): mark reminded to clear next_remind_at.
				if err := reading.MarkReminded(ctx, h.ID); err != nil {
					log.Printf("reading job: mark reminded session %d: %v", h.ID, err)
				}
			}

			if notif != nil {
				_ = notif.Notify(ctx, h.UserID, domain.EventReadingReminder, map[string]any{
					"duration_minutes": h.DurationMinutes,
				})
			}
		}
	}
}
