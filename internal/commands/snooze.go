package commands

import (
	"context"
	"strconv"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"github.com/baiest/discipline/internal/services"
	"github.com/baiest/discipline/internal/telegram"
)

type snoozeHandler struct {
	sender telegram.Sender
	users  services.UserService
	tasks  services.TaskService
}

// NewSnoozeHandler returns a Handler for the "snooze:<taskID>" inline callback.
func NewSnoozeHandler(sender telegram.Sender, users services.UserService, tasks services.TaskService) telegram.Handler {
	h := &snoozeHandler{sender: sender, users: users, tasks: tasks}
	return h.Execute
}

func (h *snoozeHandler) Execute(ctx context.Context, update tgbotapi.Update) error {
	cb := update.CallbackQuery
	if cb == nil {
		return nil
	}

	chatID := cb.Message.Chat.ID
	rawID := strings.TrimPrefix(cb.Data, "snooze:")
	taskID, err := strconv.ParseInt(rawID, 10, 64)
	if err != nil {
		_ = h.sender.AnswerCallback(ctx, cb.ID, "❌ Invalid task ID.")
		return nil
	}

	user, err := h.users.GetOrCreate(ctx, cb.From.ID, cb.From.UserName, cb.From.FirstName)
	if err != nil {
		return err
	}

	if err := h.tasks.SnoozeTask(ctx, taskID, user.ID); err != nil {
		_ = h.sender.AnswerCallback(ctx, cb.ID, "❌ Could not snooze task.")
		return err
	}

	_ = h.sender.AnswerCallback(ctx, cb.ID, "⏰ Snoozed for 5 minutes.")
	edit := tgbotapi.NewEditMessageReplyMarkup(chatID, cb.Message.MessageID,
		tgbotapi.InlineKeyboardMarkup{InlineKeyboard: [][]tgbotapi.InlineKeyboardButton{}})
	_ = h.sender.Send(ctx, edit)
	_ = h.sender.Send(ctx, tgbotapi.NewMessage(chatID, "⏰ Got it! I'll remind you again in 5 minutes."))
	return nil
}
