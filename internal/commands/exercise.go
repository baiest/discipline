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
	points   services.PointsService
	loc      *time.Location
}

// NewExerciseCommand creates the /exercise command handler.
func NewExerciseCommand(sender telegram.Sender, users services.UserService, exercise services.ExerciseService, points services.PointsService, loc *time.Location) Command {
	if loc == nil {
		loc = time.UTC
	}
	return &exerciseCommand{sender: sender, users: users, exercise: exercise, points: points, loc: loc}
}

func (c *exerciseCommand) Name() string { return "exercise" }

func (c *exerciseCommand) Execute(ctx context.Context, update tgbotapi.Update) error {
	msg := update.Message
	chatID := msg.Chat.ID

	user, err := c.users.GetOrCreate(ctx, msg.From.ID, msg.From.UserName, msg.From.FirstName)
	if err != nil {
		return err
	}

	args := strings.Fields(msg.CommandArguments())

	// /exercise with no args → show current schedule.
	if len(args) == 0 {
		habit, err := c.exercise.GetHabit(ctx, user.ID)
		if err != nil {
			return err
		}
		if habit == nil || !habit.Enabled {
			return c.sender.Send(ctx, tgbotapi.NewMessage(chatID,
				"No active exercise schedule.\n\nUsage: /exercise <HH:MM> <duration>\nExample: /exercise 07:40 10m"))
		}
		reply := tgbotapi.NewMessage(chatID, fmt.Sprintf(
			"🏃 *Exercise schedule*\n\n⏰ Daily at *%s*\n⏱ *%d minutes*\n\nUse /exercise off to disable\\.",
			escapeMD(habit.ExerciseTime), habit.DurationMinutes,
		))
		reply.ParseMode = tgbotapi.ModeMarkdownV2
		return c.sender.Send(ctx, reply)
	}

	// /exercise off → disable.
	if len(args) == 1 && strings.ToLower(args[0]) == "off" {
		if err := c.exercise.DisableHabit(ctx, user.ID); err != nil {
			return c.sender.Send(ctx, tgbotapi.NewMessage(chatID, "❌ "+err.Error()))
		}
		return c.sender.Send(ctx, tgbotapi.NewMessage(chatID, "🏃 Exercise reminders disabled."))
	}

	// /exercise done → manually log a completed session.
	if len(args) == 1 && strings.ToLower(args[0]) == "done" {
		const exercisePoints = 10
		if err := c.exercise.CompleteSession(ctx, user.ID); err != nil {
			return c.sender.Send(ctx, tgbotapi.NewMessage(chatID, "❌ "+err.Error()))
		}
		if err := c.points.AwardPoints(ctx, user.ID, exercisePoints, "Exercise session completed"); err != nil {
			return err
		}
		reply := tgbotapi.NewMessage(chatID, fmt.Sprintf(
			"💪 *Exercise logged\\!*\n\n\\+%d points — great work\\!", exercisePoints,
		))
		reply.ParseMode = tgbotapi.ModeMarkdownV2
		return c.sender.Send(ctx, reply)
	}

	// /exercise <HH:MM> <duration> → set schedule.
	if len(args) != 2 {
		return c.sender.Send(ctx, tgbotapi.NewMessage(chatID,
			"Usage: /exercise <HH:MM> <duration>\nExample: /exercise 07:40 10m\n\nUse /exercise off to disable."))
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

// NewExerciseSkipHandler returns the callback for "exercise_skip:" buttons.
// Cancels the 15-min nag and acknowledges that the user can't exercise today.
func NewExerciseSkipHandler(sender telegram.Sender, users services.UserService, exercise services.ExerciseService) telegram.Handler {
	return func(ctx context.Context, update tgbotapi.Update) error {
		cb := update.CallbackQuery
		chatID := cb.Message.Chat.ID

		user, err := users.GetOrCreate(ctx, cb.From.ID, cb.From.UserName, cb.From.FirstName)
		if err != nil {
			return err
		}

		// MarkReminded clears next_remind_at, cancelling the 15-min nag.
		_ = exercise.MarkReminded(ctx, user.ID)

		edit := tgbotapi.NewEditMessageText(chatID, cb.Message.MessageID,
			"🏃 No worries — see you tomorrow\\! 💪")
		edit.ParseMode = tgbotapi.ModeMarkdownV2
		_ = sender.Send(ctx, edit)

		return sender.AnswerCallback(ctx, cb.ID, "See you tomorrow!")
	}
}
