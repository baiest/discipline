package messages

import "fmt"

// PomodoroUsage returns the usage string for /pomodoro.
func PomodoroUsage(minMinutes int) string {
	return fmt.Sprintf("❌ Duration must be at least %dm. Example: /pomodoro 2h", minMinutes)
}

// PomodoroUsageGeneral returns the general usage string for /pomodoro.
func PomodoroUsageGeneral() string {
	return "Usage: /pomodoro <duration>\nExample: /pomodoro 2h or /pomodoro 50m"
}

// PomodoroSessionStarted returns the message when a pomodoro session begins.
// Uses MarkdownV2 — callers must set ParseMode = ModeMarkdownV2.
func PomodoroSessionStarted(blocks, focusMin, breakMin, totalMin, points int) string {
	return fmt.Sprintf(
		"🍅 *Pomodoro session*\n\n%d blocks × %d min focus \\+ %d min break\nTotal: \\~%d min \\| %d pts if completed\n\nReady to focus?",
		blocks, focusMin, breakMin, totalMin, points,
	)
}

// PomodoroFocusBlock returns the message when a focus block starts.
// Uses MarkdownV2 — callers must set ParseMode = ModeMarkdownV2.
func PomodoroFocusBlock(current, total, minutes int) string {
	return fmt.Sprintf(
		"🔥 *Focus block %d/%d started* — %d minutes\n\nPut away distractions and focus\\!",
		current, total, minutes,
	)
}

// PomodoroBreakTime returns the break message after a focus block completes.
// Uses MarkdownV2 — callers must set ParseMode = ModeMarkdownV2.
func PomodoroBreakTime(currentBlock, totalBlocks, breakMin int) string {
	return fmt.Sprintf(
		"☕ *Break time\\!* \\(block %d/%d done\\)\n\nRest for %d minutes\\. You earned it\\.",
		currentBlock, totalBlocks, breakMin,
	)
}

// PomodoroNextBlock returns the "ready?" message after a break ends.
func PomodoroNextBlock(current, total, workMin int) string {
	return fmt.Sprintf("🍅 *Focus block %d/%d* — %d minutes\n\nReady to go?",
		current, total, workMin)
}

// PomodoroSessionComplete returns the session complete congratulations message.
// Uses MarkdownV2 — callers must set ParseMode = ModeMarkdownV2.
func PomodoroSessionComplete(totalBlocks, points int) string {
	return fmt.Sprintf(
		"🎉 *Session complete\\!*\n\n%d blocks finished\\. Great work\\!\n\\+%d points added to your score\\.",
		totalBlocks, points,
	)
}

// Toasts for pomodoro callbacks.
const (
	PomodoroFocusToast = "🔥 Focus!"
	PomodoroErrInvalid = "❌ Invalid callback"
)
