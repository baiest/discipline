package commands

import (
	"context"
	"fmt"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"github.com/baiest/discipline/internal/services"
	"github.com/baiest/discipline/internal/telegram"
)

type statusCommand struct {
	sender telegram.Sender
	users  services.UserService
	tasks  services.TaskService
}

// NewStatusCommand creates the /status command handler.
func NewStatusCommand(sender telegram.Sender, users services.UserService, tasks services.TaskService) Command {
	return &statusCommand{sender: sender, users: users, tasks: tasks}
}

func (c *statusCommand) Name() string { return "status" }

func (c *statusCommand) Execute(ctx context.Context, update tgbotapi.Update) error {
	msg := update.Message
	user, err := c.users.GetOrCreate(ctx, msg.From.ID, msg.From.UserName, msg.From.FirstName)
	if err != nil {
		return err
	}

	pending, err := c.tasks.ListPendingTasks(ctx, user.ID)
	if err != nil {
		return err
	}

	text := fmt.Sprintf(
		"📊 *Status for %s*\n\n"+
			"🏆 Points: *%d*\n"+
			"🔥 Streak: *%d days*\n"+
			"📋 Pending tasks: *%d*",
		user.FirstName, user.Points, user.Streak, len(pending),
	)
	reply := tgbotapi.NewMessage(msg.Chat.ID, text)
	reply.ParseMode = tgbotapi.ModeMarkdown
	return c.sender.Send(ctx, reply)
}
