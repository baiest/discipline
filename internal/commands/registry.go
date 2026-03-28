package commands

import (
	"context"
	"fmt"
	"log"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"github.com/baiest/discipline/internal/messages"
)


// Registry maps command names to their handlers and satisfies telegram.CommandExecutor.
type Registry struct {
	commands map[string]Command
}

// NewRegistry creates an empty Registry.
func NewRegistry() *Registry {
	return &Registry{commands: make(map[string]Command)}
}

// Register adds a command. Panics on duplicate names to catch wiring errors early.
func (r *Registry) Register(cmd Command) {
	name := cmd.Name()
	if _, exists := r.commands[name]; exists {
		panic(fmt.Sprintf("command %q already registered", name))
	}
	r.commands[name] = cmd
	log.Printf("commands: registered /%s", name)
}

// Get retrieves a command by name, or nil if not found.
func (r *Registry) Get(name string) Command {
	return r.commands[name]
}

// Execute satisfies telegram.CommandExecutor — dispatches to the named command.
func (r *Registry) Execute(ctx context.Context, name string, update tgbotapi.Update) error {
	cmd := r.commands[name]
	if cmd == nil {
		log.Printf("commands: unknown command /%s", name)
		return fmt.Errorf("%w: /%s", messages.ErrUnknownCommand, name)
	}
	return cmd.Execute(ctx, update)
}

// All returns a snapshot of all registered commands.
func (r *Registry) All() []Command {
	out := make([]Command, 0, len(r.commands))
	for _, c := range r.commands {
		out = append(out, c)
	}
	return out
}
