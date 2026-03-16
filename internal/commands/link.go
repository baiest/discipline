package commands

import (
	"context"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"github.com/baiest/discipline/internal/telegram"
)

type linkCommand struct {
	sender        telegram.Sender
	jwtSecret     string
	authPublicURL string // e.g. "https://auth.yourdomain.com"
}

// NewLinkCommand creates the /login command that generates a registration token.
// authPublicURL is the externally reachable base URL of the Auth Service.
// The button opens authPublicURL/auth/app-redirect?token=<JWT>, which then
// redirects to the Flutter deep link.
// If jwtSecret is empty the command tells the user that linking is not configured.
func NewLinkCommand(sender telegram.Sender, jwtSecret, authPublicURL string) Command {
	return &linkCommand{sender: sender, jwtSecret: jwtSecret, authPublicURL: authPublicURL}
}

func (c *linkCommand) Name() string { return "login" }

func (c *linkCommand) Execute(ctx context.Context, update tgbotapi.Update) error {
	msg := update.Message

	if c.jwtSecret == "" {
		reply := tgbotapi.NewMessage(msg.Chat.ID, "⚠️ Linking is not configured\\. Ask the admin to set `JWT_SECRET`\\.")
		reply.ParseMode = tgbotapi.ModeMarkdownV2
		return c.sender.Send(ctx, reply)
	}

	token, err := c.generateLinkToken(msg.From.ID, msg.From.UserName, msg.From.FirstName)
	if err != nil {
		return fmt.Errorf("generate link token: %w", err)
	}

	url := fmt.Sprintf("%s/auth/app-redirect?token=%s", c.authPublicURL, token)

	text := "🔗 *Open the dashboard to create your account*\n\n" +
		"⏳ This link expires in *24 hours*\\.\n" +
		"Your Telegram account will be linked automatically\\."

	reply := tgbotapi.NewMessage(msg.Chat.ID, text)
	reply.ParseMode = tgbotapi.ModeMarkdownV2
	reply.ReplyMarkup = tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.InlineKeyboardButton{
				Text: "🚀 Open Dashboard",
				URL:  &url,
			},
		),
	)
	return c.sender.Send(ctx, reply)
}

// generateLinkToken creates an HMAC-SHA256 JWT containing the user's Telegram info.
// Valid for 24 hours. The Auth Service validates it with the same JWT_SECRET.
func (c *linkCommand) generateLinkToken(telegramID int64, username, firstName string) (string, error) {
	now := time.Now()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"iss":         "discipline-bot",
		"sub":         "telegram-link",
		"iat":         now.Unix(),
		"exp":         now.Add(24 * time.Hour).Unix(),
		"telegram_id": telegramID,
		"username":    username,
		"first_name":  firstName,
	})
	return token.SignedString([]byte(c.jwtSecret))
}
