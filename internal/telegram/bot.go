package telegram

import (
	"context"
	"fmt"
	"log"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

// Handler processes a single Telegram update.
type Handler func(ctx context.Context, update tgbotapi.Update) error

// Bot wraps the Telegram API client, implements Sender, and drives the update loop.
type Bot struct {
	api        *tgbotapi.BotAPI
	handler    Handler
	middleware []Middleware
}

// New creates a Bot connected to the Telegram gateway.
func New(token string, debug bool) (*Bot, error) {
	api, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		return nil, fmt.Errorf("connect telegram: %w", err)
	}
	// L4 fix: debug mode logs all HTTP traffic, including the bot token in URLs.
	// Only enable in development; never in production or CI pipelines.
	if debug {
		log.Println("WARNING: telegram debug mode is ON — bot token will appear in logs")
	}
	api.Debug = debug
	log.Printf("telegram: authorised as @%s", api.Self.UserName)
	return &Bot{api: api}, nil
}

// Use registers middleware. The first middleware is the outermost wrapper.
func (b *Bot) Use(mw ...Middleware) { b.middleware = append(b.middleware, mw...) }

// RegisterCommands pushes the command list to Telegram so it appears in the
// "/" menu inside every chat with the bot.
func (b *Bot) RegisterCommands(cmds []tgbotapi.BotCommand) error {
	cfg := tgbotapi.NewSetMyCommands(cmds...)
	_, err := b.api.Request(cfg)
	if err != nil {
		return fmt.Errorf("register commands: %w", err)
	}
	log.Printf("telegram: registered %d commands", len(cmds))
	return nil
}

// SetHandler sets the core update handler (innermost, after all middleware).
func (b *Bot) SetHandler(h Handler) { b.handler = h }

// Send implements Sender.
func (b *Bot) Send(_ context.Context, c tgbotapi.Chattable) error {
	_, err := b.api.Send(c)
	return err
}

// SendMessage implements Sender; returns the sent Message so callers can store the ID.
func (b *Bot) SendMessage(_ context.Context, c tgbotapi.Chattable) (tgbotapi.Message, error) {
	return b.api.Send(c)
}

// AnswerCallback implements Sender.
func (b *Bot) AnswerCallback(_ context.Context, callbackID, text string) error {
	_, err := b.api.Request(tgbotapi.NewCallback(callbackID, text))
	return err
}

// workerPoolSize caps the number of concurrent update handlers (M4 fix).
// This prevents a message flood from spawning unbounded goroutines and
// exhausting memory or database connections.
const workerPoolSize = 50

// Run starts long-polling and blocks until ctx is cancelled.
func (b *Bot) Run(ctx context.Context) error {
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates := b.api.GetUpdatesChan(u)
	chain := b.buildChain()

	// Semaphore channel: each slot represents one available worker.
	sem := make(chan struct{}, workerPoolSize)

	for {
		select {
		case <-ctx.Done():
			b.api.StopReceivingUpdates()
			return ctx.Err()
		case update, ok := <-updates:
			if !ok {
				return nil
			}
			sem <- struct{}{} // acquire
			go func(upd tgbotapi.Update) {
				defer func() { <-sem }() // release
				if err := chain(ctx, upd); err != nil {
					log.Printf("telegram: update %d error: %v", upd.UpdateID, err)
				}
			}(update)
		}
	}
}

// buildChain wraps b.handler with all registered middleware (outermost first).
func (b *Bot) buildChain() Handler {
	h := b.handler
	if h == nil {
		h = func(_ context.Context, _ tgbotapi.Update) error { return nil }
	}
	for i := len(b.middleware) - 1; i >= 0; i-- {
		h = b.middleware[i](h)
	}
	return h
}
