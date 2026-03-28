package commands

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"github.com/baiest/discipline/internal/messages"
	"github.com/baiest/discipline/internal/services"
	"github.com/baiest/discipline/internal/telegram"
)

type readingCommand struct {
	sender  telegram.Sender
	users   services.UserService
	reading services.ReadingService
	points  services.PointsService
	loc     *time.Location
}

// NewReadingCommand creates the /reading command handler.
func NewReadingCommand(sender telegram.Sender, users services.UserService, reading services.ReadingService, points services.PointsService, loc *time.Location) Command {
	if loc == nil {
		loc = time.UTC
	}
	return &readingCommand{sender: sender, users: users, reading: reading, points: points, loc: loc}
}

func (c *readingCommand) Name() string { return "reading" }

func (c *readingCommand) Execute(ctx context.Context, update tgbotapi.Update) error {
	msg := update.Message
	chatID := msg.Chat.ID

	user, err := c.users.GetOrCreate(ctx, msg.From.ID, msg.From.UserName, msg.From.FirstName)
	if err != nil {
		return err
	}

	args := strings.Fields(msg.CommandArguments())

	// /reading → list all sessions.
	if len(args) == 0 {
		return c.listSessions(ctx, chatID, user.ID)
	}

	sub := strings.ToLower(args[0])

	switch sub {
	case "add":
		// /reading add <name> <HH:MM>
		if len(args) != 3 {
			return c.sender.Send(ctx, tgbotapi.NewMessage(chatID, messages.ReadingAddUsage()))
		}
		return c.addSession(ctx, chatID, user.ID, args[1], args[2])

	case "remove":
		// /reading remove <name>
		if len(args) != 2 {
			return c.sender.Send(ctx, tgbotapi.NewMessage(chatID, messages.ReadingRemoveUsage()))
		}
		return c.removeSession(ctx, chatID, user.ID, args[1])

	case "enable":
		// /reading enable <name>
		if len(args) != 2 {
			return c.sender.Send(ctx, tgbotapi.NewMessage(chatID, messages.ReadingEnableUsage()))
		}
		if err := c.reading.EnableSession(ctx, user.ID, args[1]); err != nil {
			return c.sender.Send(ctx, tgbotapi.NewMessage(chatID, "❌ "+err.Error()))
		}
		return c.sender.Send(ctx, tgbotapi.NewMessage(chatID,
			messages.ReadingSessionEnabled(escapeMD(args[1]))))

	case "disable":
		// /reading disable <name>
		if len(args) != 2 {
			return c.sender.Send(ctx, tgbotapi.NewMessage(chatID, messages.ReadingDisableUsage()))
		}
		if err := c.reading.DisableSession(ctx, user.ID, args[1]); err != nil {
			return c.sender.Send(ctx, tgbotapi.NewMessage(chatID, "❌ "+err.Error()))
		}
		return c.sender.Send(ctx, tgbotapi.NewMessage(chatID,
			messages.ReadingSessionDisabled(escapeMD(args[1]))))

	default:
		return c.sender.Send(ctx, tgbotapi.NewMessage(chatID, messages.ReadingUsageGeneral()))
	}
}

func (c *readingCommand) listSessions(ctx context.Context, chatID int64, userID int64) error {
	sessions, err := c.reading.ListSessions(ctx, userID)
	if err != nil {
		return err
	}
	if len(sessions) == 0 {
		return c.sender.Send(ctx, tgbotapi.NewMessage(chatID, messages.ReadingNoSessions()))
	}

	var sb strings.Builder
	sb.WriteString(messages.ReadingListHeader())
	for _, s := range sessions {
		status := messages.ReadingSessionEnabledIcon
		if !s.Enabled {
			status = messages.ReadingSessionDisabledIcon
		}
		sb.WriteString(fmt.Sprintf("%s *%s* — %s\n",
			status, escapeMDV2(s.Name), escapeMDV2(s.ReadingTime)))
	}
	sb.WriteString(messages.ReadingListFooter())

	reply := tgbotapi.NewMessage(chatID, sb.String())
	reply.ParseMode = tgbotapi.ModeMarkdownV2
	return c.sender.Send(ctx, reply)
}

func (c *readingCommand) addSession(ctx context.Context, chatID, userID int64, name, timeStr string) error {
	if _, err := time.ParseInLocation("15:04", timeStr, c.loc); err != nil {
		return c.sender.Send(ctx, tgbotapi.NewMessage(chatID, messages.ReadingErrInvalidTime()))
	}

	if err := c.reading.AddSession(ctx, userID, name, timeStr); err != nil {
		return c.sender.Send(ctx, tgbotapi.NewMessage(chatID, "❌ "+err.Error()))
	}

	reply := tgbotapi.NewMessage(chatID,
		messages.ReadingSessionAdded(escapeMDV2(name), escapeMDV2(timeStr)))
	reply.ParseMode = tgbotapi.ModeMarkdownV2
	return c.sender.Send(ctx, reply)
}

func (c *readingCommand) removeSession(ctx context.Context, chatID, userID int64, name string) error {
	if err := c.reading.RemoveSession(ctx, userID, name); err != nil {
		return c.sender.Send(ctx, tgbotapi.NewMessage(chatID, "❌ "+err.Error()))
	}
	return c.sender.Send(ctx, tgbotapi.NewMessage(chatID,
		messages.ReadingSessionRemoved(escapeMD(name))))
}

// NewReadingStartHandler returns the callback for "reading_start:<session_id>" buttons.
func NewReadingStartHandler(sender telegram.Sender, users services.UserService, reading services.ReadingService) telegram.Handler {
	return func(ctx context.Context, update tgbotapi.Update) error {
		cb := update.CallbackQuery
		chatID := cb.Message.Chat.ID

		sessionID, err := strconv.ParseInt(strings.TrimPrefix(cb.Data, "reading_start:"), 10, 64)
		if err != nil {
			_ = sender.AnswerCallback(ctx, cb.ID, messages.ReadingErrInvalidSession())
			return nil
		}

		session, err := reading.FindByID(ctx, sessionID)
		if err != nil {
			return err
		}
		if session == nil {
			_ = sender.AnswerCallback(ctx, cb.ID, messages.ReadingErrSessionNotFound())
			return nil
		}

		if err := reading.StartSession(ctx, sessionID); err != nil {
			_ = sender.AnswerCallback(ctx, cb.ID, messages.ReadingErrGeneric())
			return err
		}

		edit := tgbotapi.NewEditMessageText(chatID, cb.Message.MessageID,
			messages.ReadingSessionStarted(escapeMDV2(session.Name), session.DurationMinutes))
		edit.ParseMode = tgbotapi.ModeMarkdownV2
		if err := sender.Send(ctx, edit); err != nil {
			return err
		}
		return sender.AnswerCallback(ctx, cb.ID, messages.ReadingGoToast())
	}
}

// NewReadingSkipHandler returns the callback for "reading_skip:<session_id>" buttons.
// Cancels the 20-min nag and acknowledges that the user can't read today.
func NewReadingSkipHandler(sender telegram.Sender, users services.UserService, reading services.ReadingService) telegram.Handler {
	return func(ctx context.Context, update tgbotapi.Update) error {
		cb := update.CallbackQuery
		chatID := cb.Message.Chat.ID

		sessionID, err := strconv.ParseInt(strings.TrimPrefix(cb.Data, "reading_skip:"), 10, 64)
		if err != nil {
			_ = sender.AnswerCallback(ctx, cb.ID, messages.ReadingErrInvalidSession())
			return nil
		}

		// MarkReminded clears next_remind_at, cancelling the 20-min nag.
		_ = reading.MarkReminded(ctx, sessionID)

		edit := tgbotapi.NewEditMessageText(chatID, cb.Message.MessageID, messages.ReadingSkippedToday())
		edit.ParseMode = tgbotapi.ModeMarkdownV2
		_ = sender.Send(ctx, edit)

		return sender.AnswerCallback(ctx, cb.ID, messages.ReadingSeeYouToast())
	}
}
