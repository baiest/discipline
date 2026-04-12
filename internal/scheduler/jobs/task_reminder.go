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

// TaskReminderJob runs every minute and notifies users when a task's due time
// has arrived. Each notification includes two inline buttons:
//   - ✅ Done  → triggers the existing done: callback
//   - ⏰ 5 min → triggers the snooze: callback (reschedules +5 minutes)
func TaskReminderJob(
	sender telegram.Sender,
	users services.UserService,
	tasks services.TaskService,
	notif notifier.Notifier,
	loc *time.Location,
	sleepStartHour, sleepEndHour int,
) func(ctx context.Context) {
	return func(ctx context.Context) {
		if inSleepWindow(time.Now(), loc, sleepStartHour, sleepEndHour) {
			return
		}

		due, err := tasks.FindDueAndUnreminded(ctx)
		if err != nil {
			log.Printf("task reminder job: find due tasks: %v", err)
			return
		}

		for _, task := range due {
			// Mark reminded before sending so a crash doesn't cause a duplicate
			// on the next minute tick.
			if err := tasks.MarkReminded(ctx, task.ID); err != nil {
				log.Printf("task reminder job: mark reminded task %d: %v", task.ID, err)
				continue
			}

			user, err := users.GetByID(ctx, task.UserID)
			if err != nil || user == nil {
				log.Printf("task reminder job: get user %d: %v", task.UserID, err)
				continue
			}

			msg := telegram.NewTTSMessage(user.TelegramID, messages.TaskReminder(task.Title))
			msg.ParseMode = tgbotapi.ModeMarkdown
			msg.ReplyMarkup = tgbotapi.NewInlineKeyboardMarkup(
				tgbotapi.NewInlineKeyboardRow(
					tgbotapi.NewInlineKeyboardButtonData(messages.BtnDone(), fmt.Sprintf("done:%d", task.ID)),
					tgbotapi.NewInlineKeyboardButtonData(messages.BtnCantDoNow(), fmt.Sprintf("fail:%d", task.ID)),
				),
			)

			sent, err := sender.SendMessage(ctx, msg)
			if err != nil {
				log.Printf("task reminder job: send to user %d: %v", user.ID, err)
			} else if err := tasks.SetLastMessageID(ctx, task.ID, sent.MessageID); err != nil {
				log.Printf("task reminder job: store message id task %d: %v", task.ID, err)
			}

			if notif != nil {
				_ = notif.Notify(ctx, task.UserID, domain.EventTaskReminder, map[string]any{
					"task_id": task.ID,
					"title":   task.Title,
					"points":  task.Points,
				})
			}
		}
	}
}
