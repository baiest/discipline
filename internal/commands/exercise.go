package commands

import (
	"context"
	"fmt"
	"strconv"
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

	// /exercise → list all sessions.
	if len(args) == 0 {
		return c.listSessions(ctx, chatID, user.ID)
	}

	sub := strings.ToLower(args[0])

	switch sub {
	case "add":
		// /exercise add <name> <HH:MM> <duration>
		if len(args) != 4 {
			return c.sender.Send(ctx, tgbotapi.NewMessage(chatID,
				"Usage: /exercise add <name> <HH:MM> <duration>\nExample: /exercise add morning 07:40 10m"))
		}
		return c.addSession(ctx, chatID, user.ID, args[1], args[2], args[3])

	case "remove":
		// /exercise remove <name>
		if len(args) != 2 {
			return c.sender.Send(ctx, tgbotapi.NewMessage(chatID,
				"Usage: /exercise remove <name>\nExample: /exercise remove morning"))
		}
		return c.removeSession(ctx, chatID, user.ID, args[1])

	case "enable":
		// /exercise enable <name>
		if len(args) != 2 {
			return c.sender.Send(ctx, tgbotapi.NewMessage(chatID,
				"Usage: /exercise enable <name>"))
		}
		if err := c.exercise.EnableSession(ctx, user.ID, args[1]); err != nil {
			return c.sender.Send(ctx, tgbotapi.NewMessage(chatID, "❌ "+err.Error()))
		}
		return c.sender.Send(ctx, tgbotapi.NewMessage(chatID,
			fmt.Sprintf("✅ Session *%s* enabled.", escapeMD(args[1]))))

	case "disable":
		// /exercise disable <name>
		if len(args) != 2 {
			return c.sender.Send(ctx, tgbotapi.NewMessage(chatID,
				"Usage: /exercise disable <name>"))
		}
		if err := c.exercise.DisableSession(ctx, user.ID, args[1]); err != nil {
			return c.sender.Send(ctx, tgbotapi.NewMessage(chatID, "❌ "+err.Error()))
		}
		return c.sender.Send(ctx, tgbotapi.NewMessage(chatID,
			fmt.Sprintf("🔕 Session *%s* disabled.", escapeMD(args[1]))))

	default:
		return c.sender.Send(ctx, tgbotapi.NewMessage(chatID,
			"Usage:\n"+
				"  /exercise                              — list sessions\n"+
				"  /exercise add <name> <HH:MM> <dur>    — add session\n"+
				"  /exercise remove <name>               — remove session\n"+
				"  /exercise enable <name>               — enable session\n"+
				"  /exercise disable <name>              — disable session\n\n"+
				"Example: /exercise add morning 07:40 10m"))
	}
}

func (c *exerciseCommand) listSessions(ctx context.Context, chatID int64, userID int64) error {
	sessions, err := c.exercise.ListSessions(ctx, userID)
	if err != nil {
		return err
	}
	if len(sessions) == 0 {
		return c.sender.Send(ctx, tgbotapi.NewMessage(chatID,
			"No exercise sessions configured\\.\n\nAdd one with:\n`/exercise add morning 07:40 10m`"))
	}

	var sb strings.Builder
	sb.WriteString("🏃 *Exercise sessions*\n\n")
	for _, s := range sessions {
		status := "✅"
		if !s.Enabled {
			status = "🔕"
		}
		sb.WriteString(fmt.Sprintf("%s *%s* — %s, %d min\n",
			status, escapeMDV2(s.Name), escapeMDV2(s.ExerciseTime), s.DurationMinutes))
	}
	sb.WriteString("\n_/exercise add \\| remove \\| enable \\| disable_")

	reply := tgbotapi.NewMessage(chatID, sb.String())
	reply.ParseMode = tgbotapi.ModeMarkdownV2
	return c.sender.Send(ctx, reply)
}

func (c *exerciseCommand) addSession(ctx context.Context, chatID, userID int64, name, timeStr, durStr string) error {
	if _, err := time.ParseInLocation("15:04", timeStr, c.loc); err != nil {
		return c.sender.Send(ctx, tgbotapi.NewMessage(chatID,
			"❌ Invalid time format. Use HH:MM (e.g. 07:40)"))
	}

	dur, err := time.ParseDuration(durStr)
	if err != nil || dur < time.Minute {
		return c.sender.Send(ctx, tgbotapi.NewMessage(chatID,
			"❌ Invalid duration. Use e.g. 10m, 30m, 1h"))
	}
	durationMinutes := int(dur.Minutes())

	if err := c.exercise.AddSession(ctx, userID, name, timeStr, durationMinutes); err != nil {
		return c.sender.Send(ctx, tgbotapi.NewMessage(chatID, "❌ "+err.Error()))
	}

	reply := tgbotapi.NewMessage(chatID, fmt.Sprintf(
		"🏃 *Session added\\!*\n\n📌 *%s* — %s, %d min\n\nI'll remind you every day\\.",
		escapeMDV2(name), escapeMDV2(timeStr), durationMinutes,
	))
	reply.ParseMode = tgbotapi.ModeMarkdownV2
	return c.sender.Send(ctx, reply)
}

func (c *exerciseCommand) removeSession(ctx context.Context, chatID, userID int64, name string) error {
	if err := c.exercise.RemoveSession(ctx, userID, name); err != nil {
		return c.sender.Send(ctx, tgbotapi.NewMessage(chatID, "❌ "+err.Error()))
	}
	return c.sender.Send(ctx, tgbotapi.NewMessage(chatID,
		fmt.Sprintf("🗑 Session *%s* removed.", escapeMD(name))))
}

// escapeMDV2 escapes characters for Telegram MarkdownV2.
func escapeMDV2(s string) string {
	replacer := strings.NewReplacer(
		"_", "\\_", "*", "\\*", "[", "\\[", "]", "\\]",
		"(", "\\(", ")", "\\)", "~", "\\~", "`", "\\`",
		">", "\\>", "#", "\\#", "+", "\\+", "-", "\\-",
		"=", "\\=", "|", "\\|", "{", "\\{", "}", "\\}",
		".", "\\.", "!", "\\!",
	)
	return replacer.Replace(s)
}

// NewExerciseStartHandler returns the callback for "exercise_start:<session_id>" buttons.
func NewExerciseStartHandler(sender telegram.Sender, users services.UserService, exercise services.ExerciseService) telegram.Handler {
	return func(ctx context.Context, update tgbotapi.Update) error {
		cb := update.CallbackQuery
		chatID := cb.Message.Chat.ID

		sessionID, err := strconv.ParseInt(strings.TrimPrefix(cb.Data, "exercise_start:"), 10, 64)
		if err != nil {
			_ = sender.AnswerCallback(ctx, cb.ID, "Invalid session")
			return nil
		}

		session, err := exercise.FindByID(ctx, sessionID)
		if err != nil {
			return err
		}
		if session == nil {
			_ = sender.AnswerCallback(ctx, cb.ID, "Session not found")
			return nil
		}

		if err := exercise.StartSession(ctx, sessionID); err != nil {
			_ = sender.AnswerCallback(ctx, cb.ID, "❌ Error")
			return err
		}

		text := fmt.Sprintf("🏃 *%s started\\!*\n\n⏱ %d minutes — go\\!",
			escapeMDV2(session.Name), session.DurationMinutes)
		edit := tgbotapi.NewEditMessageText(chatID, cb.Message.MessageID, text)
		edit.ParseMode = tgbotapi.ModeMarkdownV2
		if err := sender.Send(ctx, edit); err != nil {
			return err
		}
		return sender.AnswerCallback(ctx, cb.ID, "💪 Let's go!")
	}
}

// NewExerciseSkipHandler returns the callback for "exercise_skip:<session_id>" buttons.
// Cancels the 15-min nag and acknowledges that the user can't exercise today.
func NewExerciseSkipHandler(sender telegram.Sender, users services.UserService, exercise services.ExerciseService) telegram.Handler {
	return func(ctx context.Context, update tgbotapi.Update) error {
		cb := update.CallbackQuery
		chatID := cb.Message.Chat.ID

		sessionID, err := strconv.ParseInt(strings.TrimPrefix(cb.Data, "exercise_skip:"), 10, 64)
		if err != nil {
			_ = sender.AnswerCallback(ctx, cb.ID, "Invalid session")
			return nil
		}

		// MarkReminded clears next_remind_at, cancelling the 15-min nag.
		_ = exercise.MarkReminded(ctx, sessionID)

		edit := tgbotapi.NewEditMessageText(chatID, cb.Message.MessageID,
			"🏃 No worries — see you tomorrow\\! 💪")
		edit.ParseMode = tgbotapi.ModeMarkdownV2
		_ = sender.Send(ctx, edit)

		return sender.AnswerCallback(ctx, cb.ID, "See you tomorrow!")
	}
}
