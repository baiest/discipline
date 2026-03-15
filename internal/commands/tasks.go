package commands

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"github.com/baiest/discipline/internal/domain"
	"github.com/baiest/discipline/internal/services"
	"github.com/baiest/discipline/internal/telegram"
)

type tasksCommand struct {
	sender telegram.Sender
	users  services.UserService
	tasks  services.TaskService
	loc    *time.Location // configured app timezone for displaying due times
}

// NewTasksCommand creates the /tasks command handler.
func NewTasksCommand(sender telegram.Sender, users services.UserService, tasks services.TaskService, loc *time.Location) Command {
	if loc == nil {
		loc = time.UTC
	}
	return &tasksCommand{sender: sender, users: users, tasks: tasks, loc: loc}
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
	for i, t := range tasks {
		sb.WriteString(taskLine(i+1, t, c.loc))
	}

	// Build one inline "Done" button per task so users can complete without typing.
	rows := make([][]tgbotapi.InlineKeyboardButton, 0, len(tasks))
	for i, t := range tasks {
		btn := tgbotapi.NewInlineKeyboardButtonData(
			fmt.Sprintf("✓ %d. %s (%d pts)", i+1, truncate(t.Title, 22), t.Points),
			fmt.Sprintf("done:%d", t.ID),
		)
		rows = append(rows, tgbotapi.NewInlineKeyboardRow(btn))
	}

	reply := tgbotapi.NewMessage(msg.Chat.ID, sb.String())
	reply.ParseMode = tgbotapi.ModeMarkdown
	reply.ReplyMarkup = tgbotapi.NewInlineKeyboardMarkup(rows...)
	return c.sender.Send(ctx, reply)
}

func taskLine(i int, t *domain.Task, loc *time.Location) string {
	// M1 fix: escape Markdown special chars in the user-supplied title so it
	// cannot inject bold, links, or other formatting into the message.
	icon := "⏳"
	if t.DueAt != nil && t.DueAt.Before(time.Now()) {
		icon = "🚨"
	}

	line := fmt.Sprintf("%s *%d.* %s — %d pts", icon, i, escapeMD(t.Title), t.Points)
	if t.DueAt != nil {
		line += fmt.Sprintf(" _(⏰ %s)_", t.DueAt.In(loc).Format("15:04"))
	}
	return line + "\n"
}

// resolveTaskID converts a 1-based positional index (from the /tasks listing)
// into the actual task ID by re-fetching the current sorted pending list.
func resolveTaskID(ctx context.Context, taskSvc services.TaskService, userID int64, rawArg string) (int64, error) {
	pos, err := strconv.Atoi(rawArg)
	if err != nil || pos < 1 {
		return 0, fmt.Errorf("invalid position %q — use the number shown in /tasks", rawArg)
	}
	list, err := taskSvc.ListPendingTasks(ctx, userID)
	if err != nil {
		return 0, err
	}
	if pos > len(list) {
		return 0, fmt.Errorf("no task at position %d (you have %d pending task(s))", pos, len(list))
	}
	return list[pos-1].ID, nil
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
