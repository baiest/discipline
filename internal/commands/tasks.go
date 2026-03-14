package commands

import (
	"context"
	"fmt"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"github.com/baiest/discipline/internal/domain"
	"github.com/baiest/discipline/internal/services"
	"github.com/baiest/discipline/internal/telegram"
)

type tasksCommand struct {
	sender telegram.Sender
	users  services.UserService
	tasks  services.TaskService
}

// NewTasksCommand creates the /tasks command handler.
func NewTasksCommand(sender telegram.Sender, users services.UserService, tasks services.TaskService) Command {
	return &tasksCommand{sender: sender, users: users, tasks: tasks}
}

func (c *tasksCommand) Name() string { return "tasks" }

func (c *tasksCommand) Execute(ctx context.Context, update tgbotapi.Update) error {
	msg := update.Message
	user, err := c.users.GetOrCreate(ctx, msg.From.ID, msg.From.UserName, msg.From.FirstName)
	if err != nil {
		return err
	}

	tasks, err := c.tasks.ListPendingTasks(ctx, user.ID)
	if err != nil {
		return err
	}

	if len(tasks) == 0 {
		reply := tgbotapi.NewMessage(msg.Chat.ID, "✅ No pending tasks! Great work.")
		return c.sender.Send(ctx, reply)
	}

	var sb strings.Builder
	sb.WriteString("📋 *Pending Tasks:*\n\n")
	for _, t := range tasks {
		sb.WriteString(taskLine(t))
	}

	// Build one inline "Done" button per task so users can complete without typing.
	rows := make([][]tgbotapi.InlineKeyboardButton, 0, len(tasks))
	for _, t := range tasks {
		btn := tgbotapi.NewInlineKeyboardButtonData(
			fmt.Sprintf("✓ %s (%d pts)", truncate(t.Title, 28), t.Points),
			fmt.Sprintf("done:%d", t.ID),
		)
		rows = append(rows, tgbotapi.NewInlineKeyboardRow(btn))
	}

	reply := tgbotapi.NewMessage(msg.Chat.ID, sb.String())
	reply.ParseMode = tgbotapi.ModeMarkdown
	reply.ReplyMarkup = tgbotapi.NewInlineKeyboardMarkup(rows...)
	return c.sender.Send(ctx, reply)
}

func taskLine(t *domain.Task) string {
	icon := "⏳"
	if t.Status == domain.TaskStatusOverdue {
		icon = "❗"
	}
	// M1 fix: escape Markdown special chars in the user-supplied title so it
	// cannot inject bold, links, or other formatting into the message.
	return fmt.Sprintf("%s *[%d]* %s — %d pts\n", icon, t.ID, escapeMD(t.Title), t.Points)
}

// escapeMD escapes Telegram Markdown v1 special characters in user-supplied strings.
func escapeMD(s string) string {
	const special = "_*`["
	out := make([]byte, 0, len(s)+8)
	for i := 0; i < len(s); i++ {
		for j := 0; j < len(special); j++ {
			if s[i] == special[j] {
				out = append(out, '\\')
				break
			}
		}
		out = append(out, s[i])
	}
	return string(out)
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max-1] + "…"
}
