package commands

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"github.com/baiest/discipline/internal/domain"
	"github.com/baiest/discipline/internal/messages"
	"github.com/baiest/discipline/internal/services"
	"github.com/baiest/discipline/internal/telegram"
)

// ── done_preview: callback ────────────────────────────────────────────────────

// NewDonePreviewHandler returns the callback handler for "done_preview:<taskID>".
// It is registered for the inline buttons shown in /tasks. Instead of completing
// the task immediately, it sends a confirmation message so the user can verify
// the task details before committing.
func NewDonePreviewHandler(
	sender telegram.Sender,
	users services.UserService,
	tasks services.TaskService,
	loc *time.Location,
) telegram.Handler {
	if loc == nil {
		loc = time.UTC
	}
	return func(ctx context.Context, update tgbotapi.Update) error {
		cb := update.CallbackQuery
		chatID := cb.Message.Chat.ID

		rawID := strings.TrimPrefix(cb.Data, "done_preview:")
		taskID, err := strconv.ParseInt(rawID, 10, 64)
		if err != nil {
			_ = sender.AnswerCallback(ctx, cb.ID, messages.DoneErrInvalidID())
			return nil
		}

		user, err := users.GetOrCreate(ctx, cb.From.ID, cb.From.UserName, cb.From.FirstName)
		if err != nil {
			return err
		}

		// Re-fetch from the pending list to get up-to-date task details.
		list, err := tasks.ListPendingTasks(ctx, user.ID)
		if err != nil {
			return err
		}
		var task *domain.Task
		for _, t := range list {
			if t.ID == taskID {
				task = t
				break
			}
		}
		if task == nil {
			_ = sender.AnswerCallback(ctx, cb.ID, messages.DoneErrNotFound())
			return nil
		}

		_ = sender.AnswerCallback(ctx, cb.ID, "")
		return sendDoneConfirmationMsg(ctx, sender, chatID, task, loc)
	}
}

// ── done_confirm: callback ────────────────────────────────────────────────────

// NewDoneConfirmHandler returns the callback handler for "done_confirm:<taskID>".
// It actually completes the task and replaces the confirmation message with the
// success text.
func NewDoneConfirmHandler(
	sender telegram.Sender,
	users services.UserService,
	tasks services.TaskService,
) telegram.Handler {
	return func(ctx context.Context, update tgbotapi.Update) error {
		cb := update.CallbackQuery
		chatID := cb.Message.Chat.ID

		rawID := strings.TrimPrefix(cb.Data, "done_confirm:")
		taskID, err := strconv.ParseInt(rawID, 10, 64)
		if err != nil {
			_ = sender.AnswerCallback(ctx, cb.ID, messages.DoneErrInvalidID())
			return nil
		}

		user, err := users.GetOrCreate(ctx, cb.From.ID, cb.From.UserName, cb.From.FirstName)
		if err != nil {
			return err
		}

		task, err := tasks.CompleteTask(ctx, taskID, user.ID)
		if err != nil {
			_ = sender.AnswerCallback(ctx, cb.ID, messages.DoneErrCouldNotComplete())
			return err
		}

		_ = sender.AnswerCallback(ctx, cb.ID, messages.DoneTaskDone())
		edit := tgbotapi.NewEditMessageTextAndMarkup(chatID, cb.Message.MessageID,
			messages.DoneCompleted(task.Title, task.Points),
			tgbotapi.NewInlineKeyboardMarkup(
				tgbotapi.NewInlineKeyboardRow(
					tgbotapi.NewInlineKeyboardButtonData(messages.BtnUndo(), fmt.Sprintf("undo:%d", task.ID)),
				),
			),
		)
		return sender.Send(ctx, edit)
	}
}

// ── done_cancel: callback ─────────────────────────────────────────────────────

// NewDoneCancelHandler returns the callback handler for "done_cancel:".
// It collapses the confirmation message without taking any action.
func NewDoneCancelHandler(sender telegram.Sender) telegram.Handler {
	return func(ctx context.Context, update tgbotapi.Update) error {
		cb := update.CallbackQuery
		chatID := cb.Message.Chat.ID

		edit := tgbotapi.NewEditMessageText(chatID, cb.Message.MessageID, messages.DoneCancelled())
		if err := sender.Send(ctx, edit); err != nil {
			return err
		}
		return sender.AnswerCallback(ctx, cb.ID, messages.DoneCancelledToast())
	}
}

// ── undo: callback ────────────────────────────────────────────────────────────

// NewUndoHandler returns the callback handler for "undo:<taskID>".
// It reverts a completed task back to pending and deducts the points that were
// previously awarded. The handler is registered for the ↩️ Undo button shown
// in every task-completion success message.
func NewUndoHandler(
	sender telegram.Sender,
	users services.UserService,
	tasks services.TaskService,
	undoExpiresMinutes int,
) telegram.Handler {
	return func(ctx context.Context, update tgbotapi.Update) error {
		cb := update.CallbackQuery
		chatID := cb.Message.Chat.ID

		rawID := strings.TrimPrefix(cb.Data, "undo:")
		taskID, err := strconv.ParseInt(rawID, 10, 64)
		if err != nil {
			_ = sender.AnswerCallback(ctx, cb.ID, messages.DoneErrInvalidID())
			return nil
		}

		user, err := users.GetOrCreate(ctx, cb.From.ID, cb.From.UserName, cb.From.FirstName)
		if err != nil {
			return err
		}

		// Fetch the task to check if undo window has expired.
		// We need to get the task before calling ReopenTask because ReopenTask
		// will clear undo_expires_at.
		tempTask, err := tasks.FindByID(ctx, taskID)
		if err != nil || tempTask == nil {
			_ = sender.AnswerCallback(ctx, cb.ID, messages.DoneErrTaskNotFound())
			return err
		}
		if tempTask.UserID != user.ID {
			_ = sender.AnswerCallback(ctx, cb.ID, messages.DoneErrNotYours())
			return nil
		}
		if tempTask.UndoExpiresAt != nil && time.Now().UTC().After(*tempTask.UndoExpiresAt) {
			_ = sender.AnswerCallback(ctx, cb.ID, messages.DoneUndoExpired(undoExpiresMinutes))
			return nil
		}

		task, err := tasks.ReopenTask(ctx, taskID, user.ID)
		if err != nil {
			_ = sender.AnswerCallback(ctx, cb.ID, messages.DoneErrCouldNotUndo())
			return err
		}

		_ = sender.AnswerCallback(ctx, cb.ID, messages.DoneUndoneToast())
		edit := tgbotapi.NewEditMessageText(chatID, cb.Message.MessageID,
			messages.DoneUndone(task.Title, task.Points))
		return sender.Send(ctx, edit)
	}
}

// ── undo_history: callback ────────────────────────────────────────────────────

// NewUndoHistoryHandler returns the callback handler for "undo_history:<taskID>".
// It is similar to NewUndoHandler but does NOT validate the undo expiration window —
// it allows reverting completed tasks from the undo history at any time.
func NewUndoHistoryHandler(
	sender telegram.Sender,
	users services.UserService,
	tasks services.TaskService,
) telegram.Handler {
	return func(ctx context.Context, update tgbotapi.Update) error {
		cb := update.CallbackQuery
		chatID := cb.Message.Chat.ID

		rawID := strings.TrimPrefix(cb.Data, "undo_history:")
		taskID, err := strconv.ParseInt(rawID, 10, 64)
		if err != nil {
			_ = sender.AnswerCallback(ctx, cb.ID, messages.DoneErrInvalidID())
			return nil
		}

		user, err := users.GetOrCreate(ctx, cb.From.ID, cb.From.UserName, cb.From.FirstName)
		if err != nil {
			return err
		}

		// Fetch the task to verify ownership (but no time validation).
		tempTask, err := tasks.FindByID(ctx, taskID)
		if err != nil || tempTask == nil {
			_ = sender.AnswerCallback(ctx, cb.ID, messages.DoneErrTaskNotFound())
			return err
		}
		if tempTask.UserID != user.ID {
			_ = sender.AnswerCallback(ctx, cb.ID, messages.DoneErrNotYours())
			return nil
		}

		task, err := tasks.ReopenTask(ctx, taskID, user.ID)
		if err != nil {
			_ = sender.AnswerCallback(ctx, cb.ID, messages.DoneErrCouldNotUndo())
			return err
		}

		_ = sender.AnswerCallback(ctx, cb.ID, messages.DoneUndoneToast())
		edit := tgbotapi.NewEditMessageText(chatID, cb.Message.MessageID,
			messages.DoneUndone(task.Title, task.Points))
		return sender.Send(ctx, edit)
	}
}

// ── done: callback (reminder / nag buttons) ───────────────────────────────────

// doneDirectCommand handles the "done:<taskID>" callback emitted by reminder
// and nag inline buttons. These buttons already show the task context so no
// extra confirmation step is needed — the task is completed immediately.
// It also handles the legacy /done <position> text command for back-compat.
type doneDirectCommand struct {
	sender telegram.Sender
	users  services.UserService
	tasks  services.TaskService
}

// NewDoneCommand creates the handler used for "done:" callbacks (reminder/nag)
// and the /done text command.
func NewDoneCommand(sender telegram.Sender, users services.UserService, tasks services.TaskService) Command {
	return &doneDirectCommand{sender: sender, users: users, tasks: tasks}
}

func (c *doneDirectCommand) Name() string { return "done" }

func (c *doneDirectCommand) Execute(ctx context.Context, update tgbotapi.Update) error {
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
			return c.sender.Send(ctx, tgbotapi.NewMessage(chatID, messages.DoneUsage()))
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
			return c.sender.Send(ctx, tgbotapi.NewMessage(chatID, messages.ErrInvalidTaskID()))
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
		_ = c.sender.Send(ctx, tgbotapi.NewMessage(chatID, messages.ErrCouldNotComplete()))
		return err
	}

	successText := messages.DoneCompleted(task.Title, task.Points)
	undoMarkup := tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData(messages.BtnUndo(), fmt.Sprintf("undo:%d", task.ID)),
		),
	)

	if callbackID != "" {
		_ = c.sender.AnswerCallback(ctx, callbackID, messages.DoneTaskDone())
		edit := tgbotapi.NewEditMessageTextAndMarkup(chatID, update.CallbackQuery.Message.MessageID,
			successText, undoMarkup)
		return c.sender.Send(ctx, edit)
	}

	reply := tgbotapi.NewMessage(chatID, successText)
	reply.ReplyMarkup = undoMarkup
	return c.sender.Send(ctx, reply)
}

// ── shared helper ─────────────────────────────────────────────────────────────

// sendDoneConfirmationMsg sends the confirmation preview used by both the
// /tasks done <pos> text command and the done_preview: inline callback.
func sendDoneConfirmationMsg(ctx context.Context, sender telegram.Sender, chatID int64, task *domain.Task, loc *time.Location) error {
	lines := []string{
		"✅ *Mark as done?*",
		"",
		fmt.Sprintf("📝 %s", escapeMD(task.Title)),
		fmt.Sprintf("🏆 %d pts", task.Points),
	}
	if task.DueAt != nil {
		lines = append(lines, fmt.Sprintf("⏰ %s", task.DueAt.In(loc).Format("Mon 02 Jan, 15:04")))
	}
	if task.Recurrence != "" {
		lines = append(lines, fmt.Sprintf("🔁 %s", task.Recurrence))
	}

	msg := tgbotapi.NewMessage(chatID, strings.Join(lines, "\n"))
	msg.ParseMode = tgbotapi.ModeMarkdown
	msg.ReplyMarkup = tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData(messages.BtnYesDone(), fmt.Sprintf("done_confirm:%d", task.ID)),
			tgbotapi.NewInlineKeyboardButtonData(messages.BtnCancel(), "done_cancel:"),
		),
	)
	return sender.Send(ctx, msg)
}
