package telegram

import (
	"context"
	"log"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

// CommandExecutor dispatches a command by name. Implemented by commands.Registry
// without any import cycle — Go satisfies interfaces structurally.
type CommandExecutor interface {
	Execute(ctx context.Context, name string, update tgbotapi.Update) error
}

// Router dispatches incoming updates to the correct command or callback handler.
type Router struct {
	commands  CommandExecutor
	callbacks map[string]Handler // keyed by data prefix (e.g. "done:")
}

// NewRouter creates a Router that routes commands through the given executor.
func NewRouter(commands CommandExecutor) *Router {
	return &Router{
		commands:  commands,
		callbacks: make(map[string]Handler),
	}
}

// RegisterCallback registers a handler for callback queries whose Data starts
// with the given prefix (e.g. "done:").
func (r *Router) RegisterCallback(prefix string, h Handler) {
	r.callbacks[prefix] = h
}

// Handle dispatches a single Telegram update. It satisfies the Handler type.
func (r *Router) Handle(ctx context.Context, update tgbotapi.Update) error {
	switch {
	case update.Message != nil && update.Message.IsCommand():
		name := update.Message.Command()
		if err := r.commands.Execute(ctx, name, update); err != nil {
			log.Printf("router: command /%s error: %v", name, err)
			return err
		}

	case update.CallbackQuery != nil:
		data := update.CallbackQuery.Data
		for prefix, h := range r.callbacks {
			if strings.HasPrefix(data, prefix) {
				return h(ctx, update)
			}
		}
		log.Printf("router: unhandled callback data %q", data)
	}
	return nil
}
