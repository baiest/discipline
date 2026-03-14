package commands

import (
	"context"
	"strconv"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"github.com/baiest/discipline/internal/services"
	"github.com/baiest/discipline/internal/telegram"
)

type delTaskCommand struct {
	sender telegram.Sender
	users  services.UserService
	tasks  services.TaskService
}

// NewDelTaskCommand creates the /deltask command handler.
func NewDelTaskCommand(sender telegram.Sender, users services.UserService, tasks services.TaskService) Command {
	return &delTaskCommand{sender: sender, users: users, tasks: tasks}
}

func (c *delTaskCommand) Name() string { return "deltask" }

func (c *delTaskCommand) Execute(ctx context.Context, update tgbotapi.Update) error {
	if update.Message == nil {
		return nil
	}
	msg := update.Message
	chatID := msg.Chat.ID

	parts := strings.Fields(msg.CommandArguments())
	if len(parts) == 0 {
		return c.sender.Send(ctx, tgbotapi.NewMessage(chatID, "Usage: /deltask <task_id>"))
	}

	taskID, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		return c.sender.Send(ctx, tgbotapi.NewMessage(chatID, "❌ Invalid task ID."))
	}

	user, err := c.users.GetOrCreate(ctx, msg.From.ID, msg.From.UserName, msg.From.FirstName)
	if err != nil {
		return err
	}

	if err := c.tasks.DeleteTask(ctx, taskID, user.ID); err != nil {
		_ = c.sender.Send(ctx, tgbotapi.NewMessage(chatID, "❌ Could not delete task. Check the ID and try again."))
		return err
	}

	return c.sender.Send(ctx, tgbotapi.NewMessage(chatID, "🗑️ Task deleted."))
}
