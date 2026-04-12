package jobs

import (
	"context"
	"fmt"
	"log"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"github.com/baiest/discipline/internal/messages"
	"github.com/baiest/discipline/internal/services"
	"github.com/baiest/discipline/internal/telegram"
)

// RecurringMorningNagJob runs once a day at REMINDER_TIME and restarts the nag
// cycle for any recurring task (weekly/biweekly/monthly) that is still pending
// past its due time. It sends a fresh morning reminder and resets reminded_at
// and nag_count = 0 so the hourly nag cycle begins again from scratch.
func RecurringMorningNagJob(
	sender telegram.Sender,
	users services.UserService,
	tasks services.TaskService,
	loc *time.Location,
	sleepStartHour, sleepEndHour int,
) func(ctx context.Context) {
	return func(ctx context.Context) {
		if inSleepWindow(time.Now(), loc, sleepStartHour, sleepEndHour) {
			return
		}

		overdue, err := tasks.FindPendingRecurringOverdue(ctx)
		if err != nil {
			log.Printf("recurring morning nag: find tasks: %v", err)
			return
		}

		for _, task := range overdue {
			user, err := users.GetByID(ctx, task.UserID)
			if err != nil || user == nil {
				log.Printf("recurring morning nag: get user %d: %v", task.UserID, err)
				continue
			}

			// Remove buttons from the previous nag so stale buttons don't linger.
			if task.LastMessageID != nil {
				edit := tgbotapi.NewEditMessageReplyMarkup(
					user.TelegramID,
					*task.LastMessageID,
					tgbotapi.InlineKeyboardMarkup{InlineKeyboard: [][]tgbotapi.InlineKeyboardButton{}},
				)
				if err := sender.Send(ctx, edit); err != nil {
					log.Printf("recurring morning nag: clear buttons task %d: %v", task.ID, err)
				}
				if err := tasks.ClearLastMessageID(ctx, task.ID); err != nil {
					log.Printf("recurring morning nag: clear last message id task %d: %v", task.ID, err)
				}
			}

			// Reset nag cycle: reminded_at = now, nag_count = 0.
			if err := tasks.ResetNagCycle(ctx, task.ID); err != nil {
				log.Printf("recurring morning nag: reset nag cycle task %d: %v", task.ID, err)
				continue
			}

			msg := telegram.NewTTSMessage(user.TelegramID, messages.RecurringMorningNag(user.FirstName, task.Title))
			msg.ParseMode = tgbotapi.ModeMarkdown
			msg.ReplyMarkup = tgbotapi.NewInlineKeyboardMarkup(
				tgbotapi.NewInlineKeyboardRow(
					tgbotapi.NewInlineKeyboardButtonData(messages.BtnDone(), fmt.Sprintf("done:%d", task.ID)),
					tgbotapi.NewInlineKeyboardButtonData(messages.BtnCantDoNow(), fmt.Sprintf("fail:%d", task.ID)),
				),
			)

			sent, err := sender.SendMessage(ctx, msg)
			if err != nil {
				log.Printf("recurring morning nag: send to user %d: %v", user.ID, err)
			} else if err := tasks.SetLastMessageID(ctx, task.ID, sent.MessageID); err != nil {
				log.Printf("recurring morning nag: store message id task %d: %v", task.ID, err)
			}
		}
	}
}
