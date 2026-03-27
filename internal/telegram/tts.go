package telegram

import tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

// ttsMarker is an invisible Unicode zero-width space prepended to every
// message that the mobile app should read aloud via TTS.
// It is imperceptible in Telegram clients but detectable by the
// NotificationListenerService on Android.
const ttsMarker = "\u200B"

// NewTTSMessage creates a MessageConfig with the TTS marker embedded.
// Use this instead of tgbotapi.NewMessage for any message the mobile app
// should read aloud. The marker is stripped before speaking.
func NewTTSMessage(chatID int64, text string) tgbotapi.MessageConfig {
	return tgbotapi.NewMessage(chatID, ttsMarker+text)
}
