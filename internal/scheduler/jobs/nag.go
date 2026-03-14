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
	maxNags int,
) func(ctx context.Context) {
	return func(ctx context.Context) {
		naggable, err := tasks.FindNaggable(ctx, nagAfter, maxNags)
		if err != nil {
			log.Printf("nag job: find naggable tasks: %v", err)
			return
		}

		for _, task := range naggable {
			isOverdue := task.NagCount >= maxNags-1

			if isOverdue {
				if err := tasks.MarkOverdue(ctx, task.ID); err != nil {
					log.Printf("nag job: mark overdue task %d: %v", task.ID, err)
					continue
				}
			} else {
				if err := tasks.MarkNagged(ctx, task.ID); err != nil {
					log.Printf("nag job: mark nagged task %d: %v", task.ID, err)
					continue
				}
			}

			user, err := users.GetByID(ctx, task.UserID)
			if err != nil || user == nil {
				log.Printf("nag job: get user %d: %v", task.UserID, err)
				continue
			}

			var msg tgbotapi.MessageConfig
			if isOverdue {
				text := fmt.Sprintf(
					"🚨 *Hey, %s!*\n\nYou ignored this task too many times. It is now marked as *Overdue*:\n\n_%s_",
					user.FirstName, task.Title,
				)
				msg = tgbotapi.NewMessage(user.TelegramID, text)
				msg.ParseMode = tgbotapi.ModeMarkdown
			} else {
				text := fmt.Sprintf(
					"😤 *Hey, %s!* Have you done this yet?\n\n_%s_\n\nStop procrastinating! 💪",
					user.FirstName, task.Title,
				)
				msg = tgbotapi.NewMessage(user.TelegramID, text)
				msg.ParseMode = tgbotapi.ModeMarkdown
				msg.ReplyMarkup = tgbotapi.NewInlineKeyboardMarkup(
					tgbotapi.NewInlineKeyboardRow(
						tgbotapi.NewInlineKeyboardButtonData("✅ Done", fmt.Sprintf("done:%d", task.ID)),
						tgbotapi.NewInlineKeyboardButtonData("⏰ 5 more minutes", fmt.Sprintf("snooze:%d", task.ID)),
					),
				)
			}

			if err := sender.Send(ctx, msg); err != nil {
				log.Printf("nag job: send to user %d: %v", user.ID, err)
			}
		}
	}
}
