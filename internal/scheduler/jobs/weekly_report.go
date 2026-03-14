package jobs

import (
	"context"
	"fmt"
	"log"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"github.com/baiest/discipline/internal/services"
	"github.com/baiest/discipline/internal/telegram"
)

// WeeklyReportJob returns a job that sends every user their weekly summary.
// Designed for the "0 9 * * 0" (Sunday 09:00) schedule.
func WeeklyReportJob(
	sender telegram.Sender,
	users services.UserService,
	reports services.ReportService,
) func(ctx context.Context) {
	return func(ctx context.Context) {
		allUsers, err := users.AllUsers(ctx)
		if err != nil {
			log.Printf("weekly report job: list users: %v", err)
			return
		}

		for _, u := range allUsers {
			report, err := reports.GenerateReport(ctx, u.ID)
			if err != nil {
				log.Printf("weekly report job: generate for user %d: %v", u.ID, err)
				continue
			}

			text := fmt.Sprintf(
				"📊 *Weekly Summary for %s*\n\n"+
					"🏆 Total Points: *%d*\n"+
					"📅 Points this week: *%d*\n"+
					"🔥 Streak: *%d days*\n\n"+
					"✅ Done: %d | ⏳ Pending: %d | ❗ Overdue: %d",
				report.FirstName,
				report.TotalPoints,
				report.WeeklyPoints,
				report.Streak,
				report.TasksDone,
				report.TasksPending,
				report.TasksOverdue,
			)

			msg := tgbotapi.NewMessage(u.TelegramID, text)
			msg.ParseMode = tgbotapi.ModeMarkdown
			if err := sender.Send(ctx, msg); err != nil {
				log.Printf("weekly report job: send to user %d: %v", u.ID, err)
			}
		}
	}
}
