package commands

import (
	"context"
	"fmt"
	"strings"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"github.com/baiest/discipline/internal/domain"
	"github.com/baiest/discipline/internal/services"
	"github.com/baiest/discipline/internal/telegram"
)

const pomodoroDurationMinutes = 25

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
		return c.sender.Send(ctx, tgbotapi.NewMessage(chatID,
			"Usage: /pomodoro <duration>\nExample: /pomodoro 2h or /pomodoro 50m"))
	}

	dur, err := time.ParseDuration(args[0])
	if err != nil || dur < time.Duration(pomodoroDurationMinutes)*time.Minute {
		return c.sender.Send(ctx, tgbotapi.NewMessage(chatID,
			fmt.Sprintf("❌ Duration must be at least %dm. Example: /pomodoro 2h", pomodoroDurationMinutes)))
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

	text := formatFocusMessage(session)
	reply := tgbotapi.NewMessage(chatID, text)
	reply.ParseMode = tgbotapi.ModeMarkdown
	reply.ReplyMarkup = pomodoroDoneKeyboard(session.ID)

	if err := c.sender.Send(ctx, reply); err != nil {
		return err
	}
	return nil
}

// NewPomodoroDoneHandler returns the callback for "pomodoro_done:<sessionID>" buttons.
func NewPomodoroDoneHandler(sender telegram.Sender, users services.UserService, pomodoro services.PomodoroService) telegram.Handler {
	return func(ctx context.Context, update tgbotapi.Update) error {
		cb := update.CallbackQuery
		chatID := cb.Message.Chat.ID

		var sessionID int64
		if _, err := fmt.Sscanf(cb.Data, "pomodoro_done:%d", &sessionID); err != nil {
			_ = sender.AnswerCallback(ctx, cb.ID, "❌ Invalid callback")
			return nil
		}

		user, err := users.GetOrCreate(ctx, cb.From.ID, cb.From.UserName, cb.From.FirstName)
		if err != nil {
			return err
		}

		session, err := pomodoro.CompleteFocus(ctx, sessionID, user.ID)
		if err != nil {
			_ = sender.AnswerCallback(ctx, cb.ID, "❌ "+err.Error())
			return nil
		}

		var text string
		if session.Phase == domain.PomodoroDone {
			text = fmt.Sprintf(
				"🎉 *Session complete\\!*\n\n%d pomodoros finished\\. Well done\\!\n\\+%d points total",
				session.TotalPomodoros,
				session.TotalPomodoros*5,
			)
			edit := tgbotapi.NewEditMessageText(chatID, cb.Message.MessageID, text)
			edit.ParseMode = tgbotapi.ModeMarkdownV2
			if err := sender.Send(ctx, edit); err != nil {
				return err
			}
		} else {
			// Start break: edit current message to remove the button.
			doneText := fmt.Sprintf("✅ Pomodoro %d/%d done — *\\+5 points\\!*",
				session.CurrentPomodoro, session.TotalPomodoros)
			edit := tgbotapi.NewEditMessageText(chatID, cb.Message.MessageID, doneText)
			edit.ParseMode = tgbotapi.ModeMarkdownV2
			if err := sender.Send(ctx, edit); err != nil {
				return err
			}

			// Send break notification.
			breakMsg := tgbotapi.NewMessage(chatID, fmt.Sprintf(
				"☕ *Take a 5 minute break\\!*\n\nPomodoro %d/%d complete\\. Next one starts in 5 min\\.",
				session.CurrentPomodoro, session.TotalPomodoros,
			))
			breakMsg.ParseMode = tgbotapi.ModeMarkdownV2
			if err := sender.Send(ctx, breakMsg); err != nil {
				return err
			}
		}

		return sender.AnswerCallback(ctx, cb.ID, "✅ +5 points!")
	}
}

func formatFocusMessage(s *domain.PomodoroSession) string {
	return fmt.Sprintf("🍅 *Pomodoro %d/%d*\n%d minutes focus",
		s.CurrentPomodoro, s.TotalPomodoros, pomodoroDurationMinutes)
}

func pomodoroDoneKeyboard(sessionID int64) tgbotapi.InlineKeyboardMarkup {
	return tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("✅ Done", fmt.Sprintf("pomodoro_done:%d", sessionID)),
		),
	)
}
