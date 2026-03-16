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

const pomodoroBreakMinutes = 5
const pomodoroWorkMinutes = 25

// PomodoroTickerJob runs every minute. It detects break sessions whose 5-minute
// break has elapsed and automatically starts the next focus pomodoro.
func PomodoroTickerJob(
	sender telegram.Sender,
	users services.UserService,
	pomodoro services.PomodoroService,
) func(ctx context.Context) {
	return func(ctx context.Context) {
		breakCutoff := time.Now().UTC().Add(-time.Duration(pomodoroBreakMinutes) * time.Minute)

		ended, err := pomodoro.FindBreaksEndedBefore(ctx, breakCutoff)
		if err != nil {
			log.Printf("pomodoro ticker: find ended breaks: %v", err)
			return
		}

		for _, session := range ended {
			updated, err := pomodoro.AdvanceFromBreak(ctx, session.ID)
			if err != nil {
				log.Printf("pomodoro ticker: advance session %d: %v", session.ID, err)
				continue
			}

			user, err := users.GetByID(ctx, updated.UserID)
			if err != nil || user == nil {
				log.Printf("pomodoro ticker: get user %d: %v", updated.UserID, err)
				continue
			}

			text := fmt.Sprintf("🍅 *Pomodoro %d/%d*\n%d minutes focus",
				updated.CurrentPomodoro, updated.TotalPomodoros, pomodoroWorkMinutes)
			msg := tgbotapi.NewMessage(updated.ChatID, text)
			msg.ParseMode = tgbotapi.ModeMarkdown
			msg.ReplyMarkup = tgbotapi.NewInlineKeyboardMarkup(
				tgbotapi.NewInlineKeyboardRow(
					tgbotapi.NewInlineKeyboardButtonData("✅ Done", fmt.Sprintf("pomodoro_done:%d", updated.ID)),
				),
			)
			if err := sender.Send(ctx, msg); err != nil {
				log.Printf("pomodoro ticker: send user %d: %v", user.ID, err)
			}
		}
	}
}
