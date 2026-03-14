package commands

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"github.com/baiest/discipline/internal/services"
	"github.com/baiest/discipline/internal/telegram"
)

type doneCommand struct {
	sender telegram.Sender
	users  services.UserService
	tasks  services.TaskService
}

// NewDoneCommand creates the /done command handler.
// The same instance is registered in the command registry (for /done <id>)
// AND as a callback handler (for done:<id> inline button presses).
func NewDoneCommand(sender telegram.Sender, users services.UserService, tasks services.TaskService) Command {
	return &doneCommand{sender: sender, users: users, tasks: tasks}
}

func (c *doneCommand) Name() string { return "done" }

func (c *doneCommand) Execute(ctx context.Context, update tgbotapi.Update) error {
	var (
		chatID         int64
		userTelegramID int64
		username       string
		firstName      string
		rawID          string
		callbackID     string
	)

	switch {
	case update.CallbackQuery != nil:
		cb := update.CallbackQuery
		chatID = cb.Message.Chat.ID
		userTelegramID = cb.From.ID
		username = cb.From.UserName
		firstName = cb.From.FirstName
		rawID = strings.TrimPrefix(cb.Data, "done:")
		callbackID = cb.ID

	case update.Message != nil:
		msg := update.Message
		chatID = msg.Chat.ID
		userTelegramID = msg.From.ID
		username = msg.From.UserName
		firstName = msg.From.FirstName
		parts := strings.Fields(msg.CommandArguments())
		if len(parts) == 0 {
			return c.sender.Send(ctx, tgbotapi.NewMessage(chatID, "Usage: /done <position> — use the number from /tasks"))
		}
		rawID = parts[0]

	default:
		return nil
	}

	user, err := c.users.GetOrCreate(ctx, userTelegramID, username, firstName)
	if err != nil {
		return err
	}

	var taskID int64
	if update.CallbackQuery != nil {
		// Callback buttons embed the real task ID directly.
		taskID, err = strconv.ParseInt(rawID, 10, 64)
		if err != nil {
			return c.sender.Send(ctx, tgbotapi.NewMessage(chatID, "❌ Invalid task ID."))
		}
	} else {
		// Text command: resolve 1-based positional index from the pending list.
		taskID, err = resolveTaskID(ctx, c.tasks, user.ID, rawID)
		if err != nil {
			return c.sender.Send(ctx, tgbotapi.NewMessage(chatID, "❌ "+err.Error()))
		}
	}

	task, err := c.tasks.CompleteTask(ctx, taskID, user.ID)
	if err != nil {
		// L3 fix: return a generic message — internal error details stay in logs only.
		_ = c.sender.Send(ctx, tgbotapi.NewMessage(chatID, "❌ Could not complete task. Check the ID and try again."))
		return err // let middleware log the real error
	}

	// L3 fix: don't expose internal error details; already logged by middleware.
	// Acknowledge the inline button press and remove the keyboard (must happen within 10 s).
	if callbackID != "" {
		_ = c.sender.AnswerCallback(ctx, callbackID, "✅ Task done!")
		edit := tgbotapi.NewEditMessageReplyMarkup(chatID, update.CallbackQuery.Message.MessageID,
			tgbotapi.InlineKeyboardMarkup{InlineKeyboard: [][]tgbotapi.InlineKeyboardButton{}})
		_ = c.sender.Send(ctx, edit)
	}

	// M1 fix: task.Title is user-supplied — use plain text to prevent Markdown injection.
	reply := tgbotapi.NewMessage(chatID, fmt.Sprintf("✅ %s completed! +%d pts 🎉", task.Title, task.Points))
	return c.sender.Send(ctx, reply)
}
