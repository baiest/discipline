package commands

import (
	"context"
	"fmt"
	"strings"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"github.com/baiest/discipline/internal/messages"
	"github.com/baiest/discipline/internal/services"
	"github.com/baiest/discipline/internal/telegram"
)

const pomodoroDurationMinutes = 25
const pomodoroBreakMins = 5

type pomodoroCommand struct {
	sender   telegram.Sender
	users    services.UserService
	pomodoro services.PomodoroService
}

// NewPomodoroCommand creates the /pomodoro command handler.
func NewPomodoroCommand(sender telegram.Sender, users services.UserService, pomodoro services.PomodoroService) Command {
	return &pomodoroCommand{sender: sender, users: users, pomodoro: pomodoro}
}

func (c *pomodoroCommand) Name() string { return "pomodoro" }

func (c *pomodoroCommand) Execute(ctx context.Context, update tgbotapi.Update) error {
	msg := update.Message
	chatID := msg.Chat.ID

	args := strings.Fields(msg.CommandArguments())
	if len(args) != 1 {
		return c.sender.Send(ctx, tgbotapi.NewMessage(chatID, messages.PomodoroUsageGeneral()))
	}

	dur, err := time.ParseDuration(args[0])
	if err != nil || dur < time.Duration(pomodoroDurationMinutes)*time.Minute {
		return c.sender.Send(ctx, tgbotapi.NewMessage(chatID,
			messages.PomodoroUsage(pomodoroDurationMinutes)))
	}
	totalMinutes := int(dur.Minutes())

	user, err := c.users.GetOrCreate(ctx, msg.From.ID, msg.From.UserName, msg.From.FirstName)
	if err != nil {
		return err
	}

	session, err := c.pomodoro.StartSession(ctx, user.ID, chatID, totalMinutes)
	if err != nil {
		return c.sender.Send(ctx, tgbotapi.NewMessage(chatID, "❌ "+err.Error()))
	}

	totalPoints := session.TotalPomodoros * 5
	text := messages.PomodoroSessionStarted(
		session.TotalPomodoros,
		pomodoroDurationMinutes,
		pomodoroBreakMins,
		session.TotalPomodoros*pomodoroDurationMinutes+(session.TotalPomodoros-1)*pomodoroBreakMins,
		totalPoints,
	)
	reply := tgbotapi.NewMessage(chatID, text)
	reply.ParseMode = tgbotapi.ModeMarkdownV2
	reply.ReplyMarkup = pomodoroStartKeyboard(session.ID)
	return c.sender.Send(ctx, reply)
}

// NewPomodoroStartHandler returns the callback for "pomodoro_start:<sessionID>" buttons.
// Called when the user presses ▶ Start before a focus block.
func NewPomodoroStartHandler(sender telegram.Sender, users services.UserService, pomodoro services.PomodoroService) telegram.Handler {
	return func(ctx context.Context, update tgbotapi.Update) error {
		cb := update.CallbackQuery
		chatID := cb.Message.Chat.ID

		var sessionID int64
		if _, err := fmt.Sscanf(cb.Data, "pomodoro_start:%d", &sessionID); err != nil {
			_ = sender.AnswerCallback(ctx, cb.ID, messages.PomodoroErrInvalid())
			return nil
		}

		user, err := users.GetOrCreate(ctx, cb.From.ID, cb.From.UserName, cb.From.FirstName)
		if err != nil {
			return err
		}

		session, err := pomodoro.StartFocus(ctx, sessionID, user.ID)
		if err != nil {
			_ = sender.AnswerCallback(ctx, cb.ID, "❌ "+err.Error())
			return nil
		}

		_ = sender.AnswerCallback(ctx, cb.ID, messages.PomodoroFocusToast())

		// Edit the Start button message to remove the button.
		edit := tgbotapi.NewEditMessageText(chatID, cb.Message.MessageID,
			messages.PomodoroFocusBlock(session.CurrentPomodoro, session.TotalPomodoros, pomodoroDurationMinutes))
		edit.ParseMode = tgbotapi.ModeMarkdownV2
		return sender.Send(ctx, edit)
	}
}

func pomodoroStartKeyboard(sessionID int64) tgbotapi.InlineKeyboardMarkup {
	return tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData(messages.BtnPomodoroStart(), fmt.Sprintf("pomodoro_start:%d", sessionID)),
		),
	)
}
