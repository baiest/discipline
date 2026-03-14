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

// NagJob runs every minute and scolds the user when a task has been pending
// for longer than nagAfter since its due-time reminder was sent.
func NagJob(
	sender telegram.Sender,
	users services.UserService,
	tasks services.TaskService,
	nagAfter time.Duration,
) func(ctx context.Context) {
	return func(ctx context.Context) {
		naggable, err := tasks.FindNaggable(ctx, nagAfter)
		if err != nil {
			log.Printf("nag job: find naggable tasks: %v", err)
			return
		}

		for _, task := range naggable {
			// Reset reminded_at so the nag fires again after another nagAfter interval.
			if err := tasks.MarkReminded(ctx, task.ID); err != nil {
				log.Printf("nag job: mark reminded task %d: %v", task.ID, err)
				continue
			}

			user, err := users.GetByID(ctx, task.UserID)
			if err != nil || user == nil {
				log.Printf("nag job: get user %d: %v", task.UserID, err)
				continue
			}

			text := fmt.Sprintf(
				"😤 *Oye, %s!* ¿Ya hiciste esto?\n\n_%s_\n\n¡No lo dejes para después! 💪",
				user.FirstName, task.Title,
			)
			msg := tgbotapi.NewMessage(user.TelegramID, text)
			msg.ParseMode = tgbotapi.ModeMarkdown
			msg.ReplyMarkup = tgbotapi.NewInlineKeyboardMarkup(
				tgbotapi.NewInlineKeyboardRow(
					tgbotapi.NewInlineKeyboardButtonData("✅ Ya lo hice", fmt.Sprintf("done:%d", task.ID)),
					tgbotapi.NewInlineKeyboardButtonData("⏰ En 5 minutos", fmt.Sprintf("snooze:%d", task.ID)),
				),
			)

			if err := sender.Send(ctx, msg); err != nil {
				log.Printf("nag job: send to user %d: %v", user.ID, err)
			}
		}
	}
}
