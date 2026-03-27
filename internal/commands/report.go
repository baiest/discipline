package commands

import (
	"context"
	"fmt"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"github.com/baiest/discipline/internal/messages"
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

	text := messages.WeeklyReport(r.FirstName, r.TotalPoints, r.WeeklyPoints, r.Streak,
		r.TasksDone, r.TasksPending, r.TasksOverdue,
		r.WeeklyHydrationGlasses, r.WeeklyExerciseSessions, r.WeeklyPomodoroBlocks)

	reply := tgbotapi.NewMessage(msg.Chat.ID, text)
	reply.ParseMode = tgbotapi.ModeMarkdown
	return c.sender.Send(ctx, reply)
}
