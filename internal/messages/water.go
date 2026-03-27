package messages

import "fmt"

// WaterUsage returns the usage string for /water.
func WaterUsage() string {
	return "Usage:\n  /water <glasses_per_day> — set goal\n  /water done — log a glass manually"
}

// WaterGoalSet returns the message when a hydration goal is set.
// Uses MarkdownV2 — callers must set ParseMode = ModeMarkdownV2.
func WaterGoalSet(glasses int) string {
	ml := glasses * 250
	return fmt.Sprintf(
		"💧 *Hydration goal set\\!*\n\n🥅 %d glasses/day \\(%d ml\\)\nI'll remind you throughout the day\\.",
		glasses, ml,
	)
}

// WaterGlassLogged returns the message when a glass is logged (not yet at goal).
// Uses MarkdownV2 — callers must set ParseMode = ModeMarkdownV2.
func WaterGlassLogged(current, goal int) string {
	return fmt.Sprintf("💧 *Glass logged\\!* %d/%d\n\\+2 points", current, goal)
}

// WaterGoalComplete returns the message when the daily hydration goal is reached.
// Uses MarkdownV2 — callers must set ParseMode = ModeMarkdownV2.
func WaterGoalComplete(current, goal int) string {
	return fmt.Sprintf("🎉 *Hydration goal completed\\!*\n\n%d/%d glasses ✅\n\\+10 bonus points\\!", current, goal)
}

// WaterCallbackGlassLogged returns the callback version of WaterGlassLogged.
// Uses MarkdownV2 — callers must set ParseMode = ModeMarkdownV2.
func WaterCallbackGlassLogged(current, goal int) string {
	return fmt.Sprintf("✅ *Glass logged\\!* %d/%d\n\\+2 points", current, goal)
}

// WaterCallbackGoalComplete returns the callback version of WaterGoalComplete.
// Uses MarkdownV2 — callers must set ParseMode = ModeMarkdownV2.
func WaterCallbackGoalComplete(current, goal int) string {
	return WaterGoalComplete(current, goal)
}

// WaterDrankToast returns the callback toast showing current/goal progress.
func WaterDrankToast(current, goal int) string {
	return fmt.Sprintf("💧 %d/%d glasses", current, goal)
}

// Toasts and short error strings for water callbacks.
const (
	WaterReminderToast    = "⏰ Reminder in 10 minutes"
	WaterErrInvalidNumber = "❌ Invalid number. Example: /water 8"
	WaterErrTracking      = "❌ Error tracking glass"
	WaterErrGeneric       = "❌ Error"
)
