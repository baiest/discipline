package telegram

import (
	"context"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

// Sender abstracts outbound Telegram communication.
// Commands and jobs depend on this interface, never on the concrete Bot.
type Sender interface {
	// Send delivers any Chattable (message, edit, photo, etc.).
	Send(ctx context.Context, c tgbotapi.Chattable) error
	// SendMessage delivers a Chattable and returns the resulting Message so
	// callers can record the message ID for future edits.
	SendMessage(ctx context.Context, c tgbotapi.Chattable) (tgbotapi.Message, error)
	// AnswerCallback acknowledges an inline-keyboard button press.
	AnswerCallback(ctx context.Context, callbackID, text string) error
}
