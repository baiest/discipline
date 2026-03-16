package commands

import (
	"context"
	"fmt"
	"strings"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"github.com/baiest/discipline/internal/services"
	"github.com/baiest/discipline/internal/telegram"
)

type exerciseCommand struct {
	sender   telegram.Sender
	users    services.UserService
	exercise services.ExerciseService
	loc      *time.Location
}

// NewExerciseCommand creates the /exercise command handler.
func NewExerciseCommand(sender telegram.Sender, users services.UserService, exercise services.ExerciseService, loc *time.Location) Command {
	if loc == nil {
		loc = time.UTC
	}
	return &exerciseCommand{sender: sender, users: users, exercise: exercise, loc: loc}
}

func (c *exerciseCommand) Name() string { return "exercise" }

func (c *exerciseCommand) Execute(ctx context.Context, update tgbotapi.Update) error {
	msg := update.Message
	chatID := msg.Chat.ID

	args := strings.Fields(msg.CommandArguments())
	if len(args) != 2 {
		return c.sender.Send(ctx, tgbotapi.NewMessage(chatID,
			"Usage: /exercise <HH:MM> <duration>\nExample: /exercise 07:40 10m"))
	}

	timeStr := args[0]
	if _, err := time.ParseInLocation("15:04", timeStr, c.loc); err != nil {
		return c.sender.Send(ctx, tgbotapi.NewMessage(chatID,
			"❌ Invalid time format. Use HH:MM (e.g. 07:40)"))
	}

	dur, err := time.ParseDuration(args[1])
	if err != nil || dur < time.Minute {
		return c.sender.Send(ctx, tgbotapi.NewMessage(chatID,
			"❌ Invalid duration. Use e.g. 10m, 30m, 1h"))
	}
	durationMinutes := int(dur.Minutes())

	user, err := c.users.GetOrCreate(ctx, msg.From.ID, msg.From.UserName, msg.From.FirstName)
	if err != nil {
		return err
	}

	if err := c.exercise.SetSchedule(ctx, user.ID, timeStr, durationMinutes); err != nil {
		return c.sender.Send(ctx, tgbotapi.NewMessage(chatID, "❌ "+err.Error()))
	}

	reply := tgbotapi.NewMessage(chatID, fmt.Sprintf(
		"🏃 *Exercise schedule set\\!*\n\n⏰ Daily at %s\n⏱ %d minutes\n\nI'll remind you every day\\.",
		escapeMD(timeStr), durationMinutes,
	))
	reply.ParseMode = tgbotapi.ModeMarkdownV2
	return c.sender.Send(ctx, reply)
}

// NewExerciseStartHandler returns the callback for "exercise_start:" buttons.
func NewExerciseStartHandler(sender telegram.Sender, users services.UserService, exercise services.ExerciseService) telegram.Handler {
	return func(ctx context.Context, update tgbotapi.Update) error {
		cb := update.CallbackQuery
		chatID := cb.Message.Chat.ID

		user, err := users.GetOrCreate(ctx, cb.From.ID, cb.From.UserName, cb.From.FirstName)
		if err != nil {
			return err
		}

		habit, err := exercise.GetHabit(ctx, user.ID)
		if err != nil {
			return err
		}
		if habit == nil {
			_ = sender.AnswerCallback(ctx, cb.ID, "No exercise habit configured")
			return nil
		}

		if err := exercise.StartSession(ctx, user.ID); err != nil {
			_ = sender.AnswerCallback(ctx, cb.ID, "❌ Error")
			return err
		}

		text := fmt.Sprintf("🏃 *Exercise started\\!*\n\n⏱ %d minutes — go\\!", habit.DurationMinutes)
		edit := tgbotapi.NewEditMessageText(chatID, cb.Message.MessageID, text)
		edit.ParseMode = tgbotapi.ModeMarkdownV2
		if err := sender.Send(ctx, edit); err != nil {
			return err
		}
		return sender.AnswerCallback(ctx, cb.ID, "💪 Let's go!")
	}
}

// NewExerciseSnoozeHandler returns the callback for "exercise_snooze:" buttons.
func NewExerciseSnoozeHandler(sender telegram.Sender, users services.UserService, exercise services.ExerciseService) telegram.Handler {
	return func(ctx context.Context, update tgbotapi.Update) error {
		cb := update.CallbackQuery

		user, err := users.GetOrCreate(ctx, cb.From.ID, cb.From.UserName, cb.From.FirstName)
		if err != nil {
			return err
		}

		if err := exercise.SnoozeReminder(ctx, user.ID, 5); err != nil {
			_ = sender.AnswerCallback(ctx, cb.ID, "❌ Error")
			return err
		}

		edit := tgbotapi.NewEditMessageReplyMarkup(cb.Message.Chat.ID, cb.Message.MessageID,
			tgbotapi.InlineKeyboardMarkup{InlineKeyboard: [][]tgbotapi.InlineKeyboardButton{}})
		_ = sender.Send(ctx, edit)

		return sender.AnswerCallback(ctx, cb.ID, "⏰ Reminder in 5 minutes")
	}
}
