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

type waterCommand struct {
	sender    telegram.Sender
	users     services.UserService
	hydration services.HydrationService
	loc       *time.Location
}

// NewWaterCommand creates the /water command handler.
func NewWaterCommand(sender telegram.Sender, users services.UserService, hydration services.HydrationService, loc *time.Location) Command {
	if loc == nil {
		loc = time.UTC
	}
	return &waterCommand{sender: sender, users: users, hydration: hydration, loc: loc}
}

func (c *waterCommand) Name() string { return "water" }

func (c *waterCommand) Execute(ctx context.Context, update tgbotapi.Update) error {
	msg := update.Message
	chatID := msg.Chat.ID

	args := strings.Fields(msg.CommandArguments())
	if len(args) != 1 {
		return c.sender.Send(ctx, tgbotapi.NewMessage(chatID,
			"Usage: /water <glasses_per_day>\nExample: /water 8"))
	}

	goal, err := strconv.Atoi(args[0])
	if err != nil || goal < 1 {
		return c.sender.Send(ctx, tgbotapi.NewMessage(chatID,
			"❌ Invalid number. Example: /water 8"))
	}

	user, err := c.users.GetOrCreate(ctx, msg.From.ID, msg.From.UserName, msg.From.FirstName)
	if err != nil {
		return err
	}

	if err := c.hydration.SetGoal(ctx, user.ID, goal); err != nil {
		return c.sender.Send(ctx, tgbotapi.NewMessage(chatID, "❌ "+err.Error()))
	}

	ml := goal * 250
	reply := tgbotapi.NewMessage(chatID, fmt.Sprintf(
		"💧 *Hydration goal set\\!*\n\n🥅 %d glasses/day \\(%d ml\\)\nI'll remind you throughout the day\\.",
		goal, ml,
	))
	reply.ParseMode = tgbotapi.ModeMarkdownV2
	return c.sender.Send(ctx, reply)
}

// NewWaterDrankHandler returns the callback for "water_drank:" buttons.
func NewWaterDrankHandler(sender telegram.Sender, users services.UserService, hydration services.HydrationService, points services.PointsService, loc *time.Location) telegram.Handler {
	if loc == nil {
		loc = time.UTC
	}
	return func(ctx context.Context, update tgbotapi.Update) error {
		cb := update.CallbackQuery
		chatID := cb.Message.Chat.ID

		user, err := users.GetOrCreate(ctx, cb.From.ID, cb.From.UserName, cb.From.FirstName)
		if err != nil {
			return err
		}

		today := time.Now().In(loc).Format("2006-01-02")
		current, goal, goalReached, err := hydration.DrinkGlass(ctx, user.ID, today)
		if err != nil {
			_ = sender.AnswerCallback(ctx, cb.ID, "❌ Error tracking glass")
			return err
		}

		// Award +2 points per glass.
		if err := points.AwardPoints(ctx, user.ID, 2, "Hydration: drank a glass of water"); err != nil {
			return err
		}

		var text string
		if goalReached {
			// Bonus 10 points for hitting the daily goal.
			if err := points.AwardPoints(ctx, user.ID, 10, "Hydration goal reached!"); err != nil {
				return err
			}
			text = fmt.Sprintf("🎉 *Hydration goal completed\\!*\n\n%d/%d glasses ✅\n\\+10 bonus points\\!", current, goal)
		} else {
			text = fmt.Sprintf("✅ *Glass logged\\!* %d/%d\n\\+2 points", current, goal)
		}

		edit := tgbotapi.NewEditMessageText(chatID, cb.Message.MessageID, text)
		edit.ParseMode = tgbotapi.ModeMarkdownV2
		if err := sender.Send(ctx, edit); err != nil {
			return err
		}
		return sender.AnswerCallback(ctx, cb.ID, fmt.Sprintf("💧 %d/%d glasses", current, goal))
	}
}

// NewWaterSnoozeHandler returns the callback for "water_snooze:" buttons.
func NewWaterSnoozeHandler(sender telegram.Sender, users services.UserService, hydration services.HydrationService) telegram.Handler {
	return func(ctx context.Context, update tgbotapi.Update) error {
		cb := update.CallbackQuery

		user, err := users.GetOrCreate(ctx, cb.From.ID, cb.From.UserName, cb.From.FirstName)
		if err != nil {
			return err
		}

		if err := hydration.SnoozeReminder(ctx, user.ID, 10); err != nil {
			_ = sender.AnswerCallback(ctx, cb.ID, "❌ Error")
			return err
		}

		edit := tgbotapi.NewEditMessageReplyMarkup(cb.Message.Chat.ID, cb.Message.MessageID,
			tgbotapi.InlineKeyboardMarkup{InlineKeyboard: [][]tgbotapi.InlineKeyboardButton{}})
		_ = sender.Send(ctx, edit)

		return sender.AnswerCallback(ctx, cb.ID, "⏰ Reminder in 10 minutes")
	}
}
