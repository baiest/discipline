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

// NagJob runs every minute and scolds the user when a task has been pending
// for longer than nagAfter since its due-time reminder was sent.
// recurringNagAfter is the interval used for recurring tasks (weekly/biweekly/monthly);
// they are never marked overdue — nagging continues until the task is completed.
func NagJob(
	sender telegram.Sender,
	users services.UserService,
	tasks services.TaskService,
	nagAfter time.Duration,
	recurringNagAfter time.Duration,
	maxNags int,
	notif notifier.Notifier,
	loc *time.Location,
	sleepStartHour, sleepEndHour int,
) func(ctx context.Context) {
	return func(ctx context.Context) {
		if inSleepWindow(time.Now(), loc, sleepStartHour, sleepEndHour) {
			return
		}

		naggable, err := tasks.FindNaggable(ctx, nagAfter, maxNags, recurringNagAfter)
		if err != nil {
			log.Printf("nag job: find naggable tasks: %v", err)
			return
		}

		for _, task := range naggable {
			// Recurring tasks are never marked overdue — they keep nagging until done.
			isOverdue := task.Recurrence == domain.RecurrenceNone && task.NagCount >= maxNags-1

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

			// Remove buttons from the previous reminder/nag so stale buttons don't linger.
			if task.LastMessageID != nil {
				edit := tgbotapi.NewEditMessageReplyMarkup(
					user.TelegramID,
					*task.LastMessageID,
					tgbotapi.InlineKeyboardMarkup{InlineKeyboard: [][]tgbotapi.InlineKeyboardButton{}},
				)
				if err := sender.Send(ctx, edit); err != nil {
					log.Printf("nag job: clear buttons on message %d: %v", *task.LastMessageID, err)
				}
				if err := tasks.ClearLastMessageID(ctx, task.ID); err != nil {
					log.Printf("nag job: clear last message id task %d: %v", task.ID, err)
				}
			}

			var msg tgbotapi.MessageConfig
			if isOverdue {
				msg = telegram.NewTTSMessage(user.TelegramID, messages.TaskOverdue(user.FirstName, task.Title))
				msg.ParseMode = tgbotapi.ModeMarkdown
			} else {
				level := messages.NagLevel(task.NagCount, maxNags)
				msg = telegram.NewTTSMessage(user.TelegramID, messages.RandomScolding(level, user.FirstName, task.Title))
				msg.ParseMode = tgbotapi.ModeMarkdown
				msg.ReplyMarkup = tgbotapi.NewInlineKeyboardMarkup(
					tgbotapi.NewInlineKeyboardRow(
						tgbotapi.NewInlineKeyboardButtonData(messages.BtnDone(), fmt.Sprintf("done:%d", task.ID)),
						tgbotapi.NewInlineKeyboardButtonData(messages.BtnCantDoNow(), fmt.Sprintf("fail:%d", task.ID)),
					),
				)
			}

			sent, err := sender.SendMessage(ctx, msg)
			if err != nil {
				log.Printf("nag job: send to user %d: %v", user.ID, err)
			} else if !isOverdue {
				if err := tasks.SetLastMessageID(ctx, task.ID, sent.MessageID); err != nil {
					log.Printf("nag job: store message id task %d: %v", task.ID, err)
				}
			}

			if notif != nil {
				evType := domain.EventNag
				if isOverdue {
					evType = domain.EventTaskOverdue
				}
				_ = notif.Notify(ctx, task.UserID, evType, map[string]any{
					"task_id": task.ID,
					"title":   task.Title,
					"points":  task.Points,
				})
			}
		}
	}
}
