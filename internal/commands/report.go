package commands

import (
	"context"
	"fmt"
	"strings"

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

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("📈 *Weekly Report — %s*\n\n", r.FirstName))
	sb.WriteString(fmt.Sprintf("🏆 Total: *%d pts*  |  This week: *+%d pts*\n", r.TotalPoints, r.WeeklyPoints))
	sb.WriteString(fmt.Sprintf("🔥 Streak: *%d days*\n", r.Streak))
	sb.WriteString("\n*Tasks this week:*\n")
	sb.WriteString(fmt.Sprintf("  ✅ Done: *%d*\n", r.TasksDone))
	sb.WriteString(fmt.Sprintf("  ⏳ Pending: *%d*\n", r.TasksPending))
	sb.WriteString(fmt.Sprintf("  ❗ Overdue: *%d*\n", r.TasksOverdue))
	sb.WriteString("\n*Habits this week:*\n")
	sb.WriteString(fmt.Sprintf("  💧 Water: *%d glasses*\n", r.WeeklyHydrationGlasses))
	sb.WriteString(fmt.Sprintf("  🏃 Exercise: *%d sessions*\n", r.WeeklyExerciseSessions))
	sb.WriteString(fmt.Sprintf("  🍅 Pomodoro: *%d blocks*\n", r.WeeklyPomodoroBlocks))

	reply := tgbotapi.NewMessage(msg.Chat.ID, sb.String())
	reply.ParseMode = tgbotapi.ModeMarkdown
	return c.sender.Send(ctx, reply)
}
