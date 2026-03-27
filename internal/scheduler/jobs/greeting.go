package jobs

import (
	"context"
	"log"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"github.com/baiest/discipline/internal/domain"
	"github.com/baiest/discipline/internal/messages"
	"github.com/baiest/discipline/internal/notifier"
	"github.com/baiest/discipline/internal/services"
	"github.com/baiest/discipline/internal/telegram"
)

// GoodMorningJob fires once daily at wake-up time (SLEEP_END hour).
// It sends each user a random motivational greeting and their pending task count.
func GoodMorningJob(
	sender telegram.Sender,
	users services.UserService,
	tasks services.TaskService,
	notif notifier.Notifier,
) func(ctx context.Context) {
	return func(ctx context.Context) {
		allUsers, err := users.AllUsers(ctx)
		if err != nil {
			log.Printf("good morning job: list users: %v", err)
			return
		}

		for _, u := range allUsers {
			pending, err := tasks.ListPendingTasks(ctx, u.ID)
			if err != nil {
				log.Printf("good morning job: user %d pending tasks: %v", u.ID, err)
				continue
			}

			msg := telegram.NewTTSMessage(u.TelegramID, messages.GoodMorning(u.FirstName, len(pending)))
			msg.ParseMode = tgbotapi.ModeMarkdown
			if err := sender.Send(ctx, msg); err != nil {
				log.Printf("good morning job: send to user %d: %v", u.ID, err)
			}

			if notif != nil {
				_ = notif.Notify(ctx, u.ID, domain.EventGoodMorning, map[string]any{
					"pending_count": len(pending),
				})
			}
		}
	}
}

// GoodNightJob fires once daily at sleep time (SLEEP_START hour).
// It sends each user a random good night message with a summary of points
// earned today and any remaining pending tasks.
func GoodNightJob(
	sender telegram.Sender,
	users services.UserService,
	tasks services.TaskService,
	reports services.ReportService,
	loc *time.Location,
	notif notifier.Notifier,
) func(ctx context.Context) {
	if loc == nil {
		loc = time.UTC
	}
	return func(ctx context.Context) {
		allUsers, err := users.AllUsers(ctx)
		if err != nil {
			log.Printf("good night job: list users: %v", err)
			return
		}

		now := time.Now().In(loc)
		todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc).UTC()

		for _, u := range allUsers {
			pending, err := tasks.ListPendingTasks(ctx, u.ID)
			if err != nil {
				log.Printf("good night job: user %d pending tasks: %v", u.ID, err)
				continue
			}

			dailyPoints, err := reports.GetDailyPoints(ctx, u.ID, todayStart)
			if err != nil {
				log.Printf("good night job: user %d daily points: %v", u.ID, err)
				dailyPoints = 0
			}

			msg := telegram.NewTTSMessage(u.TelegramID, messages.GoodNight(u.FirstName, len(pending), dailyPoints))
			msg.ParseMode = tgbotapi.ModeMarkdown
			if err := sender.Send(ctx, msg); err != nil {
				log.Printf("good night job: send to user %d: %v", u.ID, err)
			}

			if notif != nil {
				_ = notif.Notify(ctx, u.ID, domain.EventGoodNight, map[string]any{
					"pending_count": len(pending),
					"daily_points":  dailyPoints,
				})
			}
		}
	}
}
