package commands

import (
	"context"
	"strconv"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"github.com/baiest/discipline/internal/services"
	"github.com/baiest/discipline/internal/telegram"
)

type failHandler struct {
	sender telegram.Sender
	users  services.UserService
	tasks  services.TaskService
}

// NewFailHandler returns a Handler for the "fail:<taskID>" inline callback.
// It marks the task as failed so it no longer appears in lists or gets nagged.
func NewFailHandler(sender telegram.Sender, users services.UserService, tasks services.TaskService) telegram.Handler {
	h := &failHandler{sender: sender, users: users, tasks: tasks}
	return h.Execute
}

func (h *failHandler) Execute(ctx context.Context, update tgbotapi.Update) error {
	cb := update.CallbackQuery
	if cb == nil {
		return nil
	}

	chatID := cb.Message.Chat.ID
	rawID := strings.TrimPrefix(cb.Data, "fail:")
	taskID, err := strconv.ParseInt(rawID, 10, 64)
	if err != nil {
		_ = h.sender.AnswerCallback(ctx, cb.ID, "❌ Invalid task ID.")
		return nil
	}

	user, err := h.users.GetOrCreate(ctx, cb.From.ID, cb.From.UserName, cb.From.FirstName)
	if err != nil {
		return err
	}

	if err := h.tasks.FailTask(ctx, taskID, user.ID); err != nil {
		_ = h.sender.AnswerCallback(ctx, cb.ID, "❌ Could not mark task as failed.")
		return err
	}

	_ = h.sender.AnswerCallback(ctx, cb.ID, "❌ Task marked as failed.")
	edit := tgbotapi.NewEditMessageReplyMarkup(chatID, cb.Message.MessageID,
		tgbotapi.InlineKeyboardMarkup{InlineKeyboard: [][]tgbotapi.InlineKeyboardButton{}})
	_ = h.sender.Send(ctx, edit)
	_ = h.sender.Send(ctx, tgbotapi.NewMessage(chatID, "Noted. This task has been marked as failed and won't bother you again."))
	return nil
}
