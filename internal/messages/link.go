package messages

import "fmt"

// LinkNotConfigured returns the message when JWT linking is not configured.
// Uses MarkdownV2 — callers must set ParseMode = ModeMarkdownV2.
func LinkNotConfigured() string {
	return "⚠️ Linking is not configured\\. Ask the admin to set `JWT_SECRET`\\."
}

// LinkWithCallback returns the message for development mode (token shown in message).
// Uses MarkdownV2 — callers must set ParseMode = ModeMarkdownV2.
func LinkWithCallback(url string) string {
	return fmt.Sprintf(
		"🔗 *Your dashboard link:*\n\n"+
			"`%s`\n\n"+
			"⏳ This link expires in *24 hours*\\.\n"+
			"Your Telegram account will be linked automatically\\.",
		url,
	)
}

// LinkWithURL returns the message for production mode (URL button).
// Uses MarkdownV2 — callers must set ParseMode = ModeMarkdownV2.
func LinkWithURL() string {
	return "🔗 *Open the dashboard to create your account*\n\n" +
		"⏳ This link expires in *24 hours*\\.\n" +
		"Your Telegram account will be linked automatically\\."
}

// Button label for the dashboard link button.
const LinkBtnDashboard = "🚀 Open Dashboard"
