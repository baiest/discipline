package messages

import "fmt"

// ExerciseAddUsage returns the usage string for /exercise add.
func ExerciseAddUsage() string {
	return "Usage: /exercise add <name> <HH:MM> <duration>\nExample: /exercise add morning 07:40 10m"
}

// ExerciseRemoveUsage returns the usage string for /exercise remove.
func ExerciseRemoveUsage() string {
	return "Usage: /exercise remove <name>\nExample: /exercise remove morning"
}

// ExerciseEnableUsage returns the usage string for /exercise enable.
func ExerciseEnableUsage() string {
	return "Usage: /exercise enable <name>"
}

// ExerciseDisableUsage returns the usage string for /exercise disable.
func ExerciseDisableUsage() string {
	return "Usage: /exercise disable <name>"
}

// ExerciseUsageGeneral returns the full usage help for /exercise.
func ExerciseUsageGeneral() string {
	return "Usage:\n" +
		"  /exercise                              — list sessions\n" +
		"  /exercise add <name> <HH:MM> <dur>    — add session\n" +
		"  /exercise remove <name>               — remove session\n" +
		"  /exercise enable <name>               — enable session\n" +
		"  /exercise disable <name>              — disable session\n\n" +
		"Example: /exercise add morning 07:40 10m"
}

// ExerciseNoSessions returns the message when no sessions are configured.
// Uses MarkdownV2 escaping — callers must set ParseMode = ModeMarkdownV2.
func ExerciseNoSessions() string {
	return "No exercise sessions configured\\.\n\nAdd one with:\n`/exercise add morning 07:40 10m`"
}

// ExerciseSessionEnabled returns the confirmation when a session is enabled.
// name should already be escaped for Markdown by the caller.
func ExerciseSessionEnabled(name string) string {
	return fmt.Sprintf("✅ Session *%s* enabled.", name)
}

// ExerciseSessionDisabled returns the confirmation when a session is disabled.
// name should already be escaped for Markdown by the caller.
func ExerciseSessionDisabled(name string) string {
	return fmt.Sprintf("🔕 Session *%s* disabled.", name)
}

// ExerciseSessionAdded returns the confirmation when a session is added.
// name and timeStr should already be escaped for MarkdownV2 by the caller.
// Uses MarkdownV2 escaping — callers must set ParseMode = ModeMarkdownV2.
func ExerciseSessionAdded(name, timeStr string, duration int) string {
	return fmt.Sprintf(
		"🏃 *Session added\\!*\n\n📌 *%s* — %s, %d min\n\nI'll remind you every day\\.",
		name, timeStr, duration,
	)
}

// ExerciseSessionRemoved returns the confirmation when a session is removed.
// name should already be escaped for Markdown by the caller.
func ExerciseSessionRemoved(name string) string {
	return fmt.Sprintf("🗑 Session *%s* removed.", name)
}

// ExerciseSessionStarted returns the message when a session is started via button.
// name should already be escaped for MarkdownV2 by the caller.
// Uses MarkdownV2 escaping — callers must set ParseMode = ModeMarkdownV2.
func ExerciseSessionStarted(name string, duration int) string {
	return fmt.Sprintf("🏃 *%s started\\!*\n\n⏱ %d minutes — go\\!", name, duration)
}

// ExerciseSkippedToday returns the message when a user skips today's session.
// Uses MarkdownV2 escaping — callers must set ParseMode = ModeMarkdownV2.
func ExerciseSkippedToday() string {
	return "🏃 No worries — see you tomorrow\\! 💪"
}

// ExerciseListHeader returns the header for the session list message.
// Uses MarkdownV2 — callers must set ParseMode = ModeMarkdownV2.
func ExerciseListHeader() string {
	return "🏃 *Exercise sessions*\n\n"
}

// ExerciseListFooter returns the footer for the session list message.
// Uses MarkdownV2 — callers must set ParseMode = ModeMarkdownV2.
func ExerciseListFooter() string {
	return "\n_/exercise add \\| remove \\| enable \\| disable_"
}

// ExerciseSessionEnabledIcon is the icon for an enabled session in the list.
const ExerciseSessionEnabledIcon = "✅"

// ExerciseSessionDisabledIcon is the icon for a disabled session in the list.
const ExerciseSessionDisabledIcon = "🔕"

// ExerciseErrInvalidTime returns the error for an invalid time format.
func ExerciseErrInvalidTime() string {
	return "❌ Invalid time format. Use HH:MM (e.g. 07:40)"
}

// ExerciseErrInvalidDuration returns the error for an invalid duration.
func ExerciseErrInvalidDuration() string {
	return "❌ Invalid duration. Use e.g. 10m, 30m, 1h"
}

// Toasts for exercise callbacks.
const (
	ExerciseErrInvalidSession = "Invalid session"
	ExerciseErrSessionNotFound = "Session not found"
	ExerciseErrGeneric        = "❌ Error"
	ExerciseGoToast           = "💪 Let's go!"
	ExerciseSeeYouToast       = "See you tomorrow!"
)
