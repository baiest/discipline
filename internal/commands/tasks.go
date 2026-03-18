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

	args := strings.Fields(msg.CommandArguments())

	// /tasks done <position> — show confirmation before completing
	if len(args) >= 2 && strings.ToLower(args[0]) == "done" {
		return c.sendDonePreview(ctx, msg.Chat.ID, user.ID, args[1])
	}

	// /tasks — list view with one inline "Done" button per task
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

	// Build one inline "Done" button per task. Tapping it shows a confirmation
	// step before the task is actually marked done.
	rows := make([][]tgbotapi.InlineKeyboardButton, 0, len(tasks))
	for i, t := range tasks {
		btn := tgbotapi.NewInlineKeyboardButtonData(
			fmt.Sprintf("✓ %d. %s (%d pts)", i+1, truncate(t.Title, 22), t.Points),
			fmt.Sprintf("done_preview:%d", t.ID),
		)
		rows = append(rows, tgbotapi.NewInlineKeyboardRow(btn))
	}

	reply := tgbotapi.NewMessage(msg.Chat.ID, sb.String())
	reply.ParseMode = tgbotapi.ModeMarkdown
	reply.ReplyMarkup = tgbotapi.NewInlineKeyboardMarkup(rows...)
	return c.sender.Send(ctx, reply)
}

// sendDonePreview resolves the positional index and shows a confirmation message
// with the task details before actually marking it done. Used by /tasks done <pos>.
func (c *tasksCommand) sendDonePreview(ctx context.Context, chatID int64, userID int64, rawPos string) error {
	pos, err := strconv.Atoi(rawPos)
	if err != nil || pos < 1 {
		return c.sender.Send(ctx, tgbotapi.NewMessage(chatID,
			"❌ Invalid position — use the number shown in /tasks"))
	}

	list, err := c.tasks.ListPendingTasks(ctx, userID)
	if err != nil {
		return err
	}
	if pos > len(list) {
		return c.sender.Send(ctx, tgbotapi.NewMessage(chatID,
			fmt.Sprintf("❌ No task at position %d (you have %d pending task(s))", pos, len(list))))
	}

	task := list[pos-1]
	return sendDoneConfirmationMsg(ctx, c.sender, chatID, task, c.loc)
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

var escapeMDTable [256]bool

func init() {
	for _, c := range []byte("_*`[") {
		escapeMDTable[c] = true
	}
}

func escapeMD(s string) string {
	out := make([]byte, 0, len(s)+8)
	for i := 0; i < len(s); i++ {
		if escapeMDTable[s[i]] {
			out = append(out, '\\')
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
