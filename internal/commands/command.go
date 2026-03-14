package commands

import (
	"context"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

// Command is the interface every bot command must satisfy.
type Command interface {
	// Name returns the command string without the leading slash, e.g. "start".
	Name() string
	// Execute processes the incoming update.
	Execute(ctx context.Context, update tgbotapi.Update) error
}
