package jobs

import (
	"context"
	"fmt"
	"log"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"github.com/baiest/discipline/internal/domain"
	"github.com/baiest/discipline/internal/notifier"
	"github.com/baiest/discipline/internal/services"
	"github.com/baiest/discipline/internal/telegram"
)

// DailyReminderJob returns a job that sends each user a morning summary of
// their pending tasks. Designed for the "0 8 * * *" schedule.
func DailyReminderJob(
	sender telegram.Sender,
	users services.UserService,
	tasks services.TaskService,
	notif notifier.Notifier,
) func(ctx context.Context) {
	return func(ctx context.Context) {
		allUsers, err := users.AllUsers(ctx)
		if err != nil {
			log.Printf("reminder job: list users: %v", err)
			return
		}
		log.Printf("reminder job: found %d user(s)", len(allUsers))

		for _, u := range allUsers {
			pending, err := tasks.ListPendingTasks(ctx, u.ID)
			if err != nil {
				log.Printf("reminder job: user %d pending tasks: %v", u.ID, err)
				continue
			}
			log.Printf("reminder job: user %d (%s) has %d pending task(s)", u.ID, u.FirstName, len(pending))

			var text string
			if len(pending) == 0 {
				text = fmt.Sprintf("☀️ *Good morning, %s!*\n\nYou have no pending tasks today. Great job keeping up! 🎉", u.FirstName)
			} else {
				text = fmt.Sprintf(
					"⏰ *Good morning, %s!*\n\nYou have *%d* pending task(s). Let's get moving! 💪\n\nUse /tasks to view them.",
					u.FirstName, len(pending),
				)
			}
			msg := tgbotapi.NewMessage(u.TelegramID, text)
			msg.ParseMode = tgbotapi.ModeMarkdown
			if err := sender.Send(ctx, msg); err != nil {
				log.Printf("reminder job: send to user %d: %v", u.ID, err)
			}

			if notif != nil {
				_ = notif.Notify(ctx, u.ID, domain.EventDailyReminder, map[string]any{
					"pending_count": len(pending),
				})
			}
		}
	}
}
