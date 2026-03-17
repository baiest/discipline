package jobs

import (
	"context"
	"fmt"
	"log"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"github.com/baiest/discipline/internal/domain"
	"github.com/baiest/discipline/internal/notifier"
	"github.com/baiest/discipline/internal/services"
	"github.com/baiest/discipline/internal/telegram"
)

const pomodoroBreakMinutes = 5
const pomodoroWorkMinutes = 25
const pomodoroPoints = 5

// PomodoroTickerJob runs every minute and drives the pomodoro state machine:
//
//  1. Focus blocks that have timed out (phase_started_at <= now-25min):
//     – Last block  → CompleteSession: award all points, send congrats.
//     – More blocks → StartBreak: send "take a break" message.
//
//  2. Breaks that have timed out (phase_started_at <= now-5min):
//     → AdvanceToWaiting: increment pomodoro counter, send "ready?" with Start button.
func PomodoroTickerJob(
	sender telegram.Sender,
	users services.UserService,
	pomodoro services.PomodoroService,
	notif notifier.Notifier,
) func(ctx context.Context) {
	return func(ctx context.Context) {
		now := time.Now().UTC()

		// ── 1. Focus blocks that expired ─────────────────────────────────────
		focusCutoff := now.Add(-time.Duration(pomodoroWorkMinutes) * time.Minute)
		focusEnded, err := pomodoro.FindFocusEndedBefore(ctx, focusCutoff)
		if err != nil {
			log.Printf("pomodoro ticker: find focus ended: %v", err)
		}

		for _, session := range focusEnded {
			user, err := users.GetByID(ctx, session.UserID)
			if err != nil || user == nil {
				log.Printf("pomodoro ticker: get user %d: %v", session.UserID, err)
				continue
			}

			if session.CurrentPomodoro >= session.TotalPomodoros {
				// Last block done — complete the session and award all points.
				completed, err := pomodoro.CompleteSession(ctx, session.ID)
				if err != nil {
					log.Printf("pomodoro ticker: complete session %d: %v", session.ID, err)
					continue
				}
				totalPoints := completed.TotalPomodoros * pomodoroPoints
				text := fmt.Sprintf(
					"🎉 *Session complete\\!*\n\n%d blocks finished\\. Great work\\!\n\\+%d points added to your score\\.",
					completed.TotalPomodoros, totalPoints,
				)
				msg := tgbotapi.NewMessage(session.ChatID, text)
				msg.ParseMode = tgbotapi.ModeMarkdownV2
				if err := sender.Send(ctx, msg); err != nil {
					log.Printf("pomodoro ticker: send congrats user %d: %v", user.ID, err)
				}

				if notif != nil {
					_ = notif.Notify(ctx, session.UserID, domain.EventPomodoroPhase, map[string]any{
						"phase":            "done",
						"total_pomodoros":   completed.TotalPomodoros,
						"current_pomodoro":  completed.CurrentPomodoro,
						"points":            totalPoints,
					})
				}
			} else {
				// More blocks left — start the break.
				if _, err := pomodoro.StartBreak(ctx, session.ID); err != nil {
					log.Printf("pomodoro ticker: start break session %d: %v", session.ID, err)
					continue
				}
				text := fmt.Sprintf(
					"☕ *Break time\\!* \\(block %d/%d done\\)\n\nRest for %d minutes\\. You earned it\\.",
					session.CurrentPomodoro, session.TotalPomodoros, pomodoroBreakMinutes,
				)
				msg := tgbotapi.NewMessage(session.ChatID, text)
				msg.ParseMode = tgbotapi.ModeMarkdownV2
				if err := sender.Send(ctx, msg); err != nil {
					log.Printf("pomodoro ticker: send break user %d: %v", user.ID, err)
				}

				if notif != nil {
					_ = notif.Notify(ctx, session.UserID, domain.EventPomodoroPhase, map[string]any{
						"phase":            "break",
						"total_pomodoros":   session.TotalPomodoros,
						"current_pomodoro":  session.CurrentPomodoro,
					})
				}
			}
		}

		// ── 2. Breaks that expired ────────────────────────────────────────────
		breakCutoff := now.Add(-time.Duration(pomodoroBreakMinutes) * time.Minute)
		breaksEnded, err := pomodoro.FindBreaksEndedBefore(ctx, breakCutoff)
		if err != nil {
			log.Printf("pomodoro ticker: find breaks ended: %v", err)
		}

		for _, session := range breaksEnded {
			user, err := users.GetByID(ctx, session.UserID)
			if err != nil || user == nil {
				log.Printf("pomodoro ticker: get user %d: %v", session.UserID, err)
				continue
			}

			updated, err := pomodoro.AdvanceToWaiting(ctx, session.ID)
			if err != nil {
				log.Printf("pomodoro ticker: advance session %d: %v", session.ID, err)
				continue
			}

			text := fmt.Sprintf("🍅 *Focus block %d/%d* — %d minutes\n\nReady to go?",
				updated.CurrentPomodoro, updated.TotalPomodoros, pomodoroWorkMinutes)
			msg := tgbotapi.NewMessage(session.ChatID, text)
			msg.ParseMode = tgbotapi.ModeMarkdown
			msg.ReplyMarkup = pomodoroStartKeyboard(updated.ID)
			if err := sender.Send(ctx, msg); err != nil {
				log.Printf("pomodoro ticker: send next block user %d: %v", user.ID, err)
			}

			if notif != nil {
				_ = notif.Notify(ctx, session.UserID, domain.EventPomodoroPhase, map[string]any{
					"phase":            "waiting",
					"total_pomodoros":   updated.TotalPomodoros,
					"current_pomodoro":  updated.CurrentPomodoro,
				})
			}
		}
	}
}

func pomodoroStartKeyboard(sessionID int64) tgbotapi.InlineKeyboardMarkup {
	return tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("▶ Start", fmt.Sprintf("pomodoro_start:%d", sessionID)),
		),
	)
}
