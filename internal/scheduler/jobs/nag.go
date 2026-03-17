package jobs

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"github.com/baiest/discipline/internal/domain"
	"github.com/baiest/discipline/internal/notifier"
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
	notif notifier.Notifier,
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
				level := NagLevel(task.NagCount, maxNags)

				text := RandomScolding(
					level,
					user.FirstName,
					task.Title,
				)

				msg = tgbotapi.NewMessage(user.TelegramID, text)
				msg.ParseMode = tgbotapi.ModeMarkdown
				msg.ReplyMarkup = tgbotapi.NewInlineKeyboardMarkup(
					tgbotapi.NewInlineKeyboardRow(
						tgbotapi.NewInlineKeyboardButtonData("✅ Done", fmt.Sprintf("done:%d", task.ID)),
						tgbotapi.NewInlineKeyboardButtonData("❌ Now I can't do the task", fmt.Sprintf("fail:%d", task.ID)),
					),
				)
			}

			if err := sender.Send(ctx, msg); err != nil {
				log.Printf("nag job: send to user %d: %v", user.ID, err)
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

var gentle = []string{
	"Hey %s, remember to do this: *%s* 🙂",
	"Quick reminder %s: *%s*",
	"%s, don't forget this task: *%s*",
}

var pressure = []string{
	"%s... you said you'd do *%s*. What happened?",
	"%s, still not done? *%s* is waiting.",
	"%s, procrastination detected. Task: *%s*",
}

var aggressive = []string{
	"%s stop procrastinating and finish *%s* 😤",
	"%s, you are ignoring *%s* again.",
	"%s, this task won't disappear: *%s*",
}

var savage = []string{
	"%s this is embarrassing. *%s* is still undone.",
	"%s, your future self is disappointed. Do *%s*.",
	"%s, you've ignored this task too long: *%s*",
}

func RandomScolding(level int, name string, task string) string {
	var pool []string

	switch level {

	case 0:
		pool = gentle

	case 1:
		pool = pressure

	case 2:
		pool = aggressive

	default:
		pool = savage
	}

	msg := pool[rand.Intn(len(pool))]

	return fmt.Sprintf(msg, name, task)
}

func NagLevel(nagCount, maxNagCount int) int {
	if maxNagCount == 0 {
		return 0
	}

	ratio := float64(nagCount) / float64(maxNagCount)

	switch {
	case ratio < 0.25:
		return 0
	case ratio < 0.5:
		return 1
	case ratio < 0.75:
		return 2
	default:
		return 3
	}
}
