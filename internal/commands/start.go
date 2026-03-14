package commands

import (
	"context"
	"fmt"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"github.com/baiest/discipline/internal/services"
	"github.com/baiest/discipline/internal/telegram"
)

type startCommand struct {
	sender telegram.Sender
	users  services.UserService
}

// NewStartCommand creates the /start command handler.
func NewStartCommand(sender telegram.Sender, users services.UserService) Command {
	return &startCommand{sender: sender, users: users}
}

func (c *startCommand) Name() string { return "start" }

func (c *startCommand) Execute(ctx context.Context, update tgbotapi.Update) error {
	msg := update.Message
	if _, err := c.users.GetOrCreate(ctx, msg.From.ID, msg.From.UserName, msg.From.FirstName); err != nil {
		return fmt.Errorf("get or create user: %w", err)
	}

	text := fmt.Sprintf(
		"👋 Welcome, *%s*\\!\n\n"+
			"I'm your *Discipline Bot* — track habits, complete tasks, and earn points\\.\n\n"+
			"*Commands:*\n"+
			"/tasks — view your pending tasks\n"+
			"/status — your points & streak\n"+
			"/done `<id>` — mark a task complete\n"+
			"/report — weekly summary",
		escapeMarkdown(msg.From.FirstName),
	)

	reply := tgbotapi.NewMessage(msg.Chat.ID, text)
	reply.ParseMode = tgbotapi.ModeMarkdownV2
	return c.sender.Send(ctx, reply)
}

// escapeMarkdown escapes characters special in Telegram MarkdownV2.
func escapeMarkdown(s string) string {
	special := []byte{'_', '*', '[', ']', '(', ')', '~', '`', '>', '#', '+', '-', '=', '|', '{', '}', '.', '!'}
	out := make([]byte, 0, len(s)*2)
	for i := 0; i < len(s); i++ {
		for _, r := range special {
			if s[i] == r {
				out = append(out, '\\')
				break
			}
		}
		out = append(out, s[i])
	}
	return string(out)
}
