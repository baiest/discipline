package commands

import (
	"context"
	"fmt"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"github.com/baiest/discipline/internal/services"
	"github.com/baiest/discipline/internal/telegram"
)

type reportCommand struct {
	sender  telegram.Sender
	users   services.UserService
	reports services.ReportService
}

// NewReportCommand creates the /report command handler.
func NewReportCommand(sender telegram.Sender, users services.UserService, reports services.ReportService) Command {
	return &reportCommand{sender: sender, users: users, reports: reports}
}

func (c *reportCommand) Name() string { return "report" }

func (c *reportCommand) Execute(ctx context.Context, update tgbotapi.Update) error {
	msg := update.Message
	user, err := c.users.GetOrCreate(ctx, msg.From.ID, msg.From.UserName, msg.From.FirstName)
	if err != nil {
		return err
	}

	r, err := c.reports.GenerateReport(ctx, user.ID)
	if err != nil {
		return fmt.Errorf("generate report: %w", err)
	}

	text := fmt.Sprintf(
		"📈 *Weekly Report for %s*\n\n"+
			"🏆 Total Points: *%d*\n"+
			"🔥 Streak: *%d days*\n"+
			"📅 Points this week: *%d*\n\n"+
			"Tasks:\n"+
			"  ✅ Done: *%d*\n"+
			"  ⏳ Pending: *%d*\n"+
			"  ❗ Overdue: *%d*",
		r.FirstName,
		r.TotalPoints,
		r.Streak,
		r.WeeklyPoints,
		r.TasksDone,
		r.TasksPending,
		r.TasksOverdue,
	)

	reply := tgbotapi.NewMessage(msg.Chat.ID, text)
	reply.ParseMode = tgbotapi.ModeMarkdown
	return c.sender.Send(ctx, reply)
}
