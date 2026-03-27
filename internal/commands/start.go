package commands

import (
	"context"
	"fmt"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"github.com/baiest/discipline/internal/messages"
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

	reply := tgbotapi.NewMessage(msg.Chat.ID, messages.Welcome(escapeMarkdown(msg.From.FirstName)))
	reply.ParseMode = tgbotapi.ModeMarkdownV2
	return c.sender.Send(ctx, reply)
}

var escapeMarkdownTable [256]bool

func init() {
	for _, c := range []byte("_*[]()~`>#+-=|{}.!") {
		escapeMarkdownTable[c] = true
	}
}

func escapeMarkdown(s string) string {
	out := make([]byte, 0, len(s)+len(s)/2)
	for i := 0; i < len(s); i++ {
		if escapeMarkdownTable[s[i]] {
			out = append(out, '\\')
		}
		out = append(out, s[i])
	}
	return string(out)
}
